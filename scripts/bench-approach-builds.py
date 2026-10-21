"""Measure fixed-fixture generation/build workflows with isolated warm caches.

Usage: python3 scripts/bench-approach-builds.py OUTPUT.json
This is a research harness, not a general Velo build wrapper.
"""

from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import sys
import tempfile
import time

ROOT = Path(__file__).resolve().parents[1]
MODULE = ROOT / "benchmarks/approaches"
MODES = ["Existing", "GenerateBinary", "GoGenerate", "GenerateSingleFile", "OverlayGenerate", "OverlayCached"]


def execute(args, cwd, env):
    result = subprocess.run(args, cwd=cwd, env=env, text=True, capture_output=True)
    if result.returncode:
        raise RuntimeError(f"{args}:\n{result.stdout}\n{result.stderr}")
    return result.stdout.strip()


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    output = Path(sys.argv[1]).resolve()
    env = dict(os.environ, GOWORK="off", GOMAXPROCS="1", GOEXPERIMENT="", GOFLAGS="")
    rows = []
    verification = []
    with tempfile.TemporaryDirectory(prefix="velo-build-approaches-") as tmp:
        # Go uses the physical working-directory path. macOS /var is a symlink
        # to /private/var, so overlay keys must use resolved paths as well.
        temp = Path(tmp).resolve()
        src = temp / "source"
        shutil.copytree(MODULE, src)
        mod = (src / "go.mod").read_text().replace("=> ../..", "=> " + json.dumps(str(ROOT)))
        (src / "go.mod").write_text(mod)
        generator = temp / "velogen"
        execute(["go", "build", "-o", str(generator), "./cmd/velogen"], ROOT, env)
        model = src / "models/models.go"
        generated = src / "models/velo.gen.go"
        original_model = model.read_bytes()
        original_generated = generated.read_bytes()
        tool_hash = digest(generator)
        binary = temp / "probe"
        seed_cache = temp / "seed-cache"
        seed_cache.mkdir()
        seed_env = dict(env, GOCACHE=str(seed_cache))
        build = ["go", "build", "-trimpath", "-buildvcs=false", "-o", str(binary)]
        # Populate dependencies once; copying and initial tool compilation are
        # excluded from timing. Each mode then owns its own build cache.
        execute(build + ["./cmd/buildprobe"], src, seed_env)
        version = execute(["go", "version"], src, env)
        platform = execute(["go", "env", "GOOS", "GOARCH"], src, env).splitlines()
        mode_envs = {}
        for mode in MODES:
            cache = temp / ("cache-" + mode)
            shutil.copytree(seed_cache, cache)
            mode_envs[mode] = dict(env, GOCACHE=str(cache))

        def run(mode):
            run_env = mode_envs[mode]
            backing_dir = temp / ("generated-" + mode)
            backing_dir.mkdir(exist_ok=True)
            if mode.startswith("Overlay"):
                generated.unlink(missing_ok=True)
            else:
                generated.write_bytes(original_generated)
            # File preparation above restores equivalent fixture state. The
            # timer includes cache lookup, generation, overlay JSON, and build.
            start = time.perf_counter_ns()
            gen_ms = 0.0
            overlay = None
            if mode == "GenerateBinary":
                gen_start = time.perf_counter_ns()
                execute([str(generator), "./models"], src, run_env)
                gen_ms = (time.perf_counter_ns() - gen_start) / 1e6
            elif mode == "GoGenerate":
                gen_start = time.perf_counter_ns()
                execute(["go", "generate", "./models"], src, run_env)
                gen_ms = (time.perf_counter_ns() - gen_start) / 1e6
            elif mode == "GenerateSingleFile":
                gen_start = time.perf_counter_ns()
                execute([str(generator), "-input", str(model), "-output", str(generated)], src, run_env)
                gen_ms = (time.perf_counter_ns() - gen_start) / 1e6
            elif mode.startswith("Overlay"):
                gen_start = time.perf_counter_ns()
                key = hashlib.sha256(model.read_bytes() + tool_hash.encode() + version.encode() + repr(platform).encode()).hexdigest()
                backing = backing_dir / (key + ".go")
                if mode == "OverlayGenerate" or not backing.exists():
                    # Fixed single-file fixture only: no package discovery or
                    # imported model dependency graph is needed in this test.
                    execute([str(generator), "-input", str(model), "-output", str(backing)], src, run_env)
                overlay = backing_dir / "overlay.json"
                overlay.write_text(json.dumps({"Replace": {str(generated): str(backing)}}))
                gen_ms = (time.perf_counter_ns() - gen_start) / 1e6
                if backing.read_bytes() != original_generated:
                    raise RuntimeError("overlay generated source differs")
            build_start = time.perf_counter_ns()
            args = build + (["-overlay", str(overlay)] if overlay else []) + ["./cmd/buildprobe"]
            execute(args, src, run_env)
            build_ms = (time.perf_counter_ns() - build_start) / 1e6
            total_ms = (time.perf_counter_ns() - start) / 1e6
            if not mode.startswith("Overlay") and generated.read_bytes() != original_generated:
                raise RuntimeError("generated source differs")
            result = execute([str(binary)], src, run_env)
            if result != "true <nil> []\ntrue <nil> []\ntrue <nil> []":
                raise RuntimeError("build probe result differs: " + result)
            return gen_ms, build_ms, total_ms, digest(binary)

        # Warm each complete workflow, including the go-run generator cache.
        for mode in MODES:
            run(mode)
        for state in ["unchanged", "model_edit"]:
            for round_number in range(5):
                if state == "model_edit":
                    # A fresh source edit invalidates the model package. Rule
                    # semantics stay the same so generated output is identical.
                    model.write_bytes(original_model + f"\n// Build sample {round_number}.\n".encode())
                hashes = {}
                for mode in MODES[round_number:] + MODES[:round_number]:
                    gen_ms, build_ms, total_ms, sha = run(mode)
                    rows.append(dict(state=state, round=round_number + 1, mode=mode,
                                     generation_ms=gen_ms, build_ms=build_ms, total_ms=total_ms))
                    hashes[mode] = sha
                verification.append(dict(state=state, round=round_number + 1, binary_sha256=hashes,
                                         identical=len(set(hashes.values())) == 1))
                print(f"{state} round {round_number + 1}: binaries identical={len(set(hashes.values())) == 1}", flush=True)

        summary = []
        for state in ["unchanged", "model_edit"]:
            for mode in MODES:
                samples = [r for r in rows if r["state"] == state and r["mode"] == mode]
                summary.append(dict(state=state, mode=mode, samples=len(samples),
                    median_ms=statistics.median(r["total_ms"] for r in samples),
                    min_ms=min(r["total_ms"] for r in samples), max_ms=max(r["total_ms"] for r in samples),
                    generation_ms=statistics.median(r["generation_ms"] for r in samples),
                    build_ms=statistics.median(r["build_ms"] for r in samples)))
        result = dict(date=datetime.now(timezone.utc).isoformat(), go=version, platform=platform,
                      gomaxprocs=1, root_commit=execute(["git", "rev-parse", "HEAD"], ROOT, env),
                      generator_sha256=tool_hash, model_sha256=hashlib.sha256(original_model).hexdigest(),
                      generated_sha256=hashlib.sha256(original_generated).hexdigest(),
                      notes=["Dirty checkout runtime; see report for source hashes.",
                             "Isolated warm caches; no cold toolchain timing.",
                             "Overlay modes and GenerateSingleFile use a known source file; GenerateBinary and GoGenerate use package discovery.",
                             "Compiler flags: -trimpath -buildvcs=false; GOMAXPROCS=1.",
                             "Model edit is a source comment; rules and emitted code stay unchanged.",
                             "Generator compilation, seed cache copies, and output verification are outside timing."],
                      rows=rows, summary=summary, verification=verification)
        output.write_text(json.dumps(result, indent=2) + "\n")
        print(f"Wrote {output}")


if __name__ == "__main__":
    main()
