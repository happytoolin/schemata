"""Build the support and timing matrix from pinned cases and five-sample medians."""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path


ROOT = Path(__file__).resolve().parents[1]
MODULE = ROOT / "benchmarks" / "validator"
NATIVE = {
    "-", "required", "min", "max", "len", "gt", "gte", "lt", "lte", "eq", "ne",
    "oneof", "eqfield", "nefield", "gtfield", "gtefield", "ltfield", "ltefield",
    "unique", "dive", "ascii_alnum", "alpha", "alphanum", "alphaunicode",
    "alphanumunicode", "ascii", "printascii", "hex", "slug", "number", "numeric",
    "boolean", "lowercase", "uppercase", "uuid4", "email", "http_url", "ipv4",
    "ipv6", "date", "datetime", "finite", "contains", "containsany", "excludes",
    "excludesall", "startswith", "endswith", "startsnotwith", "endsnotwith",
}
MAPPINGS = {"hexadecimal": "hex", "uuid4_rfc4122": "uuid4", "datetime": "date / datetime"}
SCOPES = {
    "required": "Supported scalars, slices, scalar pointers and struct pointers. Empty-slice policy differs.",
    "min": "Numeric or rune/slice length bounds. No time.Duration, time.Time, maps or unsigned types.",
    "max": "Numeric or rune/slice length bounds. No time.Duration, time.Time, maps or unsigned types.",
    "len": "Numeric equality or rune/slice length. Invalid UTF-8 fails.",
    "gt": "Numeric or rune/slice length comparison.",
    "gte": "Numeric or rune/slice length comparison.",
    "lt": "Numeric or rune/slice length comparison.",
    "lte": "Numeric or rune/slice length comparison.",
    "eq": "Supported scalar equality; length for slices.",
    "ne": "Supported scalar inequality; length for slices.",
    "eqfield": "Same-type scalar siblings, including scalar pointers.",
    "nefield": "Same-type scalar siblings, including scalar pointers.",
    "gtfield": "Same-type numeric siblings. No string length or time comparison.",
    "gtefield": "Same-type numeric siblings. No string length or time comparison.",
    "ltfield": "Same-type numeric siblings. No string length or time comparison.",
    "ltefield": "Same-type numeric siblings. No string length or time comparison.",
    "unique": "Slices of string, int, int64 or bool. No maps, arrays or unique=Field.",
    "dive": "Slices, including nested structs and scalar pointers. No map keys or arrays.",
    "-": "Skips a field. No validation work is done for that field.",
    "oneof": "Strings only. Test adapter translates whitespace/quoted alternatives to Velo pipes.",
    "hexadecimal": "Mapped to hex. Velo rejects 0x and 0X prefixes.",
    "uuid4": "Canonical version 4 UUID with RFC variant; either hex letter case.",
    "uuid4_rfc4122": "Mapped to uuid4. Only copied canonical test values establish agreement.",
    "email": "Velo follows its documented net/mail contract. Three copied cases differ.",
    "http_url": "Velo permits HTTP/HTTPS with a hostname and forbids user credentials.",
    "ipv4": "Dotted decimal IPv4 without leading zeros or mapped IPv6.",
    "ipv6": "IPv6 without zones or mapped IPv4 addresses.",
    "datetime": "Only date and RFC3339 layouts can map to Velo. Copied cases test the date layout.",
    "date": "Velo Gregorian YYYY-MM-DD rule; reached through upstream datetime mapping.",
    "hex": "Velo nonempty ASCII hex digits. Upstream calls this hexadecimal.",
    "ascii_alnum": "Velo ASCII letters/digits rule; empty input passes.",
    "slug": "Velo lowercase ASCII letters/digits with single internal hyphens.",
    "finite": "Velo float64 finiteness rule.",
}


def read_json(path):
    return json.loads(Path(path).read_text())


def sample_pair(samples, prefix):
    velo = samples.get(prefix + "/Velo")
    peer = samples.get(prefix + "/GoPlayground")
    if not velo or not peer:
        return None
    if velo["samples"] != 5 or peer["samples"] != 5:
        raise ValueError(f"Expected five samples: {prefix}")
    return {
        "velo": velo,
        "peer": peer,
        "peer_over_velo": peer["ns"] / velo["ns"],
        "sample_ranges_overlap": not (
            velo["max_ns"] < peer["min_ns"] or peer["max_ns"] < velo["min_ns"]
        ),
    }


def profiles(path):
    result = {}
    for line in Path(path).read_text().splitlines()[1:]:
        location, statements, count = line.rsplit(" ", 2)
        result[location] = (int(statements), int(count))
    return result


def coverage(baseline, added):
    before = profiles(baseline)
    extra = profiles(added)
    if before.keys() != extra.keys() or any(before[k][0] != extra[k][0] for k in before):
        raise ValueError("Coverage profiles do not describe the same runtime source")
    total = sum(s for s, _ in before.values())
    covered = sum(s for s, count in before.values() if count)
    combined = sum(s for k, (s, count) in before.items() if count or extra[k][1])
    return {
        "statements": total,
        "baseline_covered": covered,
        "combined_covered": combined,
        "added_statements": combined - covered,
        "baseline_percent": 100 * covered / total,
        "combined_percent": 100 * combined / total,
    }


def ratio(pair):
    return f"{pair['peer_over_velo']:.2f}×" if pair else "—"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bench", required=True)
    parser.add_argument("--cases", required=True)
    parser.add_argument("--environment", required=True)
    parser.add_argument("--baseline-cover", required=True)
    parser.add_argument("--added-cover", required=True)
    parser.add_argument("--output", required=True)
    parser.add_argument("--date", required=True)
    args = parser.parse_args()
    environment = read_json(args.environment)
    for name, expected_hash in environment["source_sha256"].items():
        if hashlib.sha256((ROOT / name).read_bytes()).hexdigest() != expected_hash:
            raise ValueError(f"Source changed after timing: {name}")
    inventory = read_json(MODULE / "upstream" / "inventory.json")
    results = read_json(args.cases)
    samples = {r["name"]: r for r in read_json(args.bench)["rows"]}
    manifest = read_json(MODULE / "testdata" / "upstream" / "manifest.json")
    expected_ids = {r["id"] for r in inventory["records"] if r["imported"]}
    if expected_ids != {r["id"] for r in results} or len(results) != len(expected_ids):
        raise ValueError("Correctness report does not match the imported corpus")
    for r in results:
        if r["velo_accepted"] != r["expected"] and not r.get("difference"):
            raise ValueError(f"Unclassified acceptance difference: {r['id']}")
        if r["velo_accepted"] == r["expected"] and not r["issues_equal"] and not r.get("issue_difference"):
            raise ValueError(f"Unclassified issue difference: {r['id']}")
    imported = Counter(r["rule"] for r in results if r["source"] != "struct")
    excluded = Counter(r["rule"] for r in inventory["records"] if not r["imported"] and r["source"] != "struct")
    differences = Counter(r["rule"] for r in results if r["source"] != "struct" and (r.get("difference") or r.get("issue_difference")))
    by_function = Counter(r["function"] for r in results)
    sources = Counter(r["source"] for r in results)
    tracked = Counter(r["source"] for r in inventory["records"])
    calls = read_json(MODULE / "testdata" / "captures.json")
    captured_functions = {r["function"] for r in calls["calls"] if r["function"] in inventory["test_functions"]}
    source_counts = {fn: Counter(r["source"] for r in results if r["function"] == fn) for fn in inventory["test_functions"]}
    rows = []
    for rule in sorted(set(inventory["rules"]) | NATIVE):
        native = MAPPINGS.get(rule, rule if rule in NATIVE else "")
        upstream = rule in inventory["rules"]
        if not native:
            status, scope = "Unsupported", "Velo rejects this assertion or control feature."
        elif not upstream:
            status = "Velo rule / different upstream name"
            scope = SCOPES.get(rule, "Documented Velo rule.")
        else:
            status = "Supported subset" if rule not in MAPPINGS else "Mapped subset"
            scope = SCOPES.get(rule, "Strings and non-nil string pointers. See the Velo contract.")
        benchmarks = {}
        for state in ("valid", "invalid"):
            for mode in ("Check", "AllIssues"):
                pair = sample_pair(samples, f"BenchmarkUpstreamRules/{rule}/{state}/{mode}")
                if pair:
                    benchmarks[f"{state}/{mode}"] = pair
        rows.append({
            "upstream_rule": rule, "velo_rule": native, "status": status, "scope": scope,
            "imported_cases": imported[rule], "excluded_extracted_cases": excluded[rule],
            "difference_cases": differences[rule], "benchmarks": benchmarks,
        })
    core = []
    for name in sorted({n.removeprefix("BenchmarkUpstreamCore/").rsplit("/", 1)[0]
                        for n in samples if n.startswith("BenchmarkUpstreamCore/")}):
        pair = sample_pair(samples, "BenchmarkUpstreamCore/" + name)
        if pair:
            core.append({"name": name, **pair})
    structs = []
    for name in sorted({n.removeprefix("BenchmarkUpstreamStructs/").rsplit("/", 1)[0]
                        for n in samples if n.startswith("BenchmarkUpstreamStructs/")}):
        pair = sample_pair(samples, "BenchmarkUpstreamStructs/" + name)
        if pair:
            structs.append({"name": name, **pair})
    cov = coverage(args.baseline_cover, args.added_cover)
    report = {
        "date": args.date, "upstream": manifest, "coverage": cov, "environment": environment,
        "imported_cases": len(results), "imported_rule_names": len(imported),
        "case_sources": dict(sources), "tracked_sources": dict(tracked),
        "original_calls": tracked["var"] + tracked["struct"],
        "functions_with_captured_calls": len(captured_functions),
        "capture_evidence": read_json(MODULE / "testdata" / "captures.json.manifest.json"),
        "source_test_functions": len(inventory["test_functions"]),
        "functions_with_imported_cases": len(by_function),
        "acceptance_differences": [r for r in results if r.get("difference")],
        "issue_differences": [r for r in results if r.get("issue_difference")],
        "rules": rows, "core": core, "structs": structs,
    }
    output = Path(args.output)
    output.with_suffix(".json").write_text(json.dumps(report, indent=2, ensure_ascii=False) + "\n")
    text = [
        "# Upstream validator support and speed matrix",
        "",
        f"Recorded {args.date}. Upstream: go-playground/validator {inventory['version']}.",
        "",
        f"The adapter runs **{len(results)} cases across {len(imported)} upstream tag names** from "
        f"{len(by_function)} of the {len(inventory['test_functions'])} main test functions. "
        f"All {len(inventory['test_functions'])} main upstream test functions passed during capture. "
        f"The capture records {tracked['var'] + tracked['struct']} executed validation calls, including expected panics and unsupported APIs. "
        f"Calls occur in {len(captured_functions)} main test functions and two callback helpers. "
        "Some tests only check configuration or error metadata and make no validation call.",
        "",
        "| Case source | Runnable cases | Tracked entries | Meaning |",
        "|---|---:|---:|---|",
        f"| Variable calls | {sources['var']} | {tracked['var']} | Actual upstream Var/VarWithValue inputs, including context variants. |",
        f"| Complete structs | {sources['struct']} | {tracked['struct']} | All assertions on the captured struct must be transferable. |",
        f"| Field groups | {sources['field']} | {tracked['field']} | Captured field value and full field tag; replayed through the peer field API. |",
        f"| Individual rules | {sources['rule']} | {tracked['rule']} | One rule from a combined tag, with the captured value and source tag retained. |",
        "",
        "Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. "
        "They do not establish support for the original combined tag, omission directive, or complete struct. "
        "Unsupported complete cases remain blocked in the inventory even when their individual rules can run. "
        "These counts do not claim complete upstream compatibility.",
        "",
        f"**{len(results) - len(report['acceptance_differences'])} runnable cases agree on acceptance.** "
        f"{len(report['acceptance_differences'])} cases have fixed acceptance differences. "
        f"{len(report['issue_differences'])} further case has a fixed error-list difference. "
        "A new difference fails the tests. There are also 29 local core cases, outside these counts.",
        "",
        "## Method",
        "",
        "The source snapshot contains the unmodified upstream module, fixtures and MIT license. "
        "The manifest pins the module version, module checksum and file SHA-256 hashes. "
        "The capture command copies it to a temporary directory and instruments validation calls in the main test file. "
        "The original assertions, input evaluation order and expected panics remain active. "
        "The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. "
        "The saved capture pins its own checksum, source manifest and recorder code. "
        "Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. "
        "Reflection is confined to the test-only recorder and the peer library. Velo uses generated typed models.",
        "",
        "The importer attempts complete structs, variable calls, field groups and isolated rules. "
        "It rejects unsupported types, rules, OR assertions and APIs with a reason. "
        "It does not strip unsupported assertions to make a complete struct appear compatible. "
        "Partial/filtered struct APIs, custom callbacks, runtime registration and omission directives remain feature gaps. "
        "Whole-struct acceptance preserves the recorded required-struct option. "
        "Independent field/rule checks use Var or VarWithValue and preserve sibling values. "
        "Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.",
        "",
        "Complete upstream structs have a separate timing table by source function. "
        "Individual rule groups use variable calls and derived field/rule cases. "
        "Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. "
        "Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. "
        "Check compares boolean acceptance; the peer still constructs its normal errors on failure. "
        "AllIssues compares identical normalized issue lists with reused destination buffers; peer error creation and conversion are included. "
        "The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. "
        "No JSON decoding, generation, I/O or compilation is timed.",
        "",
        f"Each result is the median of five serial {environment['benchtime']} samples with one Go execution thread. "
        "Engine order alternates by round. The raw log records the CPU, Go version and platform. "
        "The workstation was not CPU pinned. Sample ranges are recorded in JSON; they are not latency percentiles. "
        "B/op and allocs/op are Go benchmark averages across the rotated cases. Fractional allocation averages can display as zero. "
        "Core bounds may combine rules, so their ratios cannot be assigned to each individual rule. "
        "An empty cell means that this corpus has no equivalent timed case in that state.",
        "",
        "## Local core behavior",
        "",
        "This table uses local supplemental fixtures. The dive values also reproduce the upstream field-array benchmark inputs. "
        "The tests cover scalar zero values, required pointers, Unicode length, sibling bounds, nested pointers, slice traversal, "
        "all Velo result modes, first-error order, issue limits and preservation of existing destination entries. "
        "The empty case measures an API call with no field assertions. It cannot predict complete-request speed.",
        "",
        "| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
        "|---|---:|---:|---:|---:|",
    ]
    for r in core:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += ["", "## Complete upstream structs", "",
             "Each row groups complete captured struct inputs from one source function and acceptance state. "
             "All assertions must transfer, and both engines must return the same normalized issue list. "
             "The Check result measures acceptance. AllIssues includes peer issue conversion.", "",
             "| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
             "|---|---:|---:|---:|---:|"]
    for r in structs:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += [
        "", "## Rule matrix", "",
        "A supported subset describes Velo's model and rule scope. Agreement on replayed values does not prove complete semantic equivalence. "
        "Velo's own contract remains authoritative. Unsupported rules have no Velo speed result.",
        "",
        "| Upstream rule | Velo rule | Support | Run / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |",
        "|---|---|---|---:|---:|---:|---:|---|",
    ]
    for r in rows:
        b = r["benchmarks"]
        text.append(f"| {r['upstream_rule']} | {r['velo_rule'] or '—'} | {r['status']} | {r['imported_cases']} / {r['excluded_extracted_cases']} | "
                    f"{r['difference_cases']} | {ratio(b.get('valid/Check'))} / {ratio(b.get('invalid/Check'))} | "
                    f"{ratio(b.get('valid/AllIssues'))} / {ratio(b.get('invalid/AllIssues'))} | {r['scope']} |")
    text += ["", "## Fixed contract differences", "",
             "| Source case | Reason | Velo / peer acceptance |", "|---|---|---|"]
    for r in report["acceptance_differences"]:
        text.append(f"| {r['id']} | {r['difference']['reason']} | {r['velo_accepted']} / {r['expected']} |")
    for r in report["issue_differences"]:
        text.append(f"| {r['id']} | {r['issue_difference']} | Both reject; issue lists differ |")
    text += [
        "",
        "Local core tests also fix the empty-slice and invalid UTF-8 length differences. "
        "They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.",
        "", "## Runtime statement coverage", "",
        f"The existing root tests cover **{cov['baseline_percent']:.2f}%** of runtime statements. "
        f"The union with the new upstream and core tests covers **{cov['combined_percent']:.2f}%** "
        f"({cov['added_statements']} additional statements out of {cov['statements']}). "
        "Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. "
        "New input and contract coverage can add value even when the same statements were already covered.",
        "", "## Next optimization candidates", "",
        "The rows below have the largest Velo valid AllIssues time in this corpus. "
        "Use them to select a profile target. Confirm the application input mix before changing a helper. "
        "Keep the replayed cases, fixed differences and mode parity checks as correctness gates.",
        "",
        "| Rule | Velo valid ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |",
        "|---|---:|---:|---:|---|",
    ]
    candidates = sorted((r for r in rows if "valid/AllIssues" in r["benchmarks"]),
                        key=lambda r: r["benchmarks"]["valid/AllIssues"]["velo"]["ns"], reverse=True)[:8]
    for r in candidates:
        b = r["benchmarks"]["valid/AllIssues"]
        text.append(f"| {r['upstream_rule']} | {b['velo']['ns']:.2f} | {ratio(b)} | {b['velo']['allocs']:g} | {b['sample_ranges_overlap']} |")
    text += [
        "", "## Reproduce", "",
        "Run correctness first in benchmarks/validator:", "", "```sh",
        "# After changing the source pin or recorder:",
        "go run ./cmd/upstream-capture",
        "# Normal deterministic generation:",
        "go generate ./...",
        "go run ./cmd/upstream-import -source testdata/upstream -output upstream -check",
        "go run github.com/happytoolin/velo/cmd/velogen -check ./...",
        "go test ./...", "go test -race ./...", "go vet ./...",
        "VELO_UPSTREAM_REPORT=/tmp/upstream-cases.json go test -run '^TestUpstream' \\",
        "  -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-added.cover .",
        "GOMAXPROCS=4 go test -run '^$' -fuzz '^FuzzUpstreamModes$' -fuzztime=15s -parallel=4 .",
        "```", "", "Then run the baseline coverage and timing from the repository root:", "", "```sh",
        "go test -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-baseline.cover .",
        "sh scripts/bench-upstream.sh /tmp/upstream-bench.txt",
        "python3 scripts/bench-summary.py /tmp/upstream-bench.txt",
        "python3 scripts/build-upstream-matrix.py --bench /tmp/upstream-bench.json \\",
        "  --environment /tmp/upstream-bench.environment.json \\",
        "  --cases /tmp/upstream-cases.json --baseline-cover /tmp/upstream-baseline.cover \\",
        "  --added-cover /tmp/upstream-added.cover --output /tmp/upstream-matrix.md \\",
        f"  --date {args.date}", "```", "",
        "The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. "
        "CI checks both imported cases and generated validators. "
        "Use the JSON matrix for absolute timings, allocations, sample ranges and source hashes. "
        "Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.",
        "", "## Source-function accounting", "",
        "Imported means replayed input cases from that function. It does not mean the complete function was ported. "
        "A zero means no runnable cases were transferred by the current extraction patterns.", "",
        "| Upstream test function | Var | Struct | Field | Rule | Blocked entries |", "|---|---:|---:|---:|---:|---:|",
    ]
    excluded_functions = Counter(r["function"] for r in inventory["records"] if not r["imported"])
    for fn in inventory["test_functions"]:
        c = source_counts[fn]
        text.append(f"| {fn} | {c['var']} | {c['struct']} | {c['field']} | {c['rule']} | {excluded_functions[fn]} |")
    text += ["", f"Source inventory: {len(inventory['records'])} captured records. "
             "Excluded records are available in benchmarks/validator/upstream/inventory.json. "
             "The pinned source and license are in benchmarks/validator/testdata/upstream.", ""]
    output.write_text("\n".join(text))
    print(f"Wrote {len(rows)} rule rows and {len(core)} core rows to {output}")


if __name__ == "__main__":
    main()
