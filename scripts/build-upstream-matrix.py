"""Build the support and timing matrix from pinned cases and five-sample medians."""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import shlex


ROOT = Path(__file__).resolve().parents[1]
MODULE = ROOT / "benchmarks" / "validator"
CONDITIONALS = {
    "required_if", "required_unless", "required_with", "required_with_all", "required_without", "required_without_all",
    "excluded_if", "excluded_unless", "excluded_with", "excluded_with_all", "excluded_without", "excluded_without_all", "skip_unless",
}
NATIVE = {
    "-", "required", "min", "max", "len", "gt", "gte", "lt", "lte", "eq", "ne",
    "oneof", "noneof", "oneofci", "noneofci", "eqfield", "nefield", "gtfield", "gtefield", "ltfield", "ltefield",
    "unique", "dive", "keys", "endkeys", "eqcsfield", "necsfield", "gtcsfield", "gtecsfield", "ltcsfield", "ltecsfield", "ascii_alnum", "alpha", "alphanum", "alphaunicode",
    "alphanumunicode", "ascii", "printascii", "hex", "hexadecimal", "slug", "number", "numeric",
    "boolean", "lowercase", "uppercase", "uuid4", "uuid4_rfc4122", "email", "http_url", "ipv4",
    "ipv6", "date", "datetime", "finite", "contains", "containsany", "excludes",
    "excludesall", "startswith", "endswith", "startsnotwith", "endsnotwith",
    "omitempty", "omitzero", "omitnil", "structonly", "nostructlevel",
    "url", "https_url", "uri", "json", "uuid", "uuid_rfc4122", "uuid3", "uuid5", "uuid3_rfc4122", "uuid5_rfc4122",
    "ulid", "e164", "semver", "hostname", "hostname_rfc1123", "fqdn", "ip", "cidr", "cidrv4", "cidrv6",
    "latitude", "longitude", "port",
    "base64", "base64url", "base64rawurl", "base32", "html", "html_encoded", "url_encoded", "datauri", "multibyte",
    "jwt", "md4", "md5", "sha256", "sha384", "sha512", "ripemd128", "ripemd160", "tiger128", "tiger160", "tiger192",
    "mongodb", "alphaspace", "alphanumspace", "containsrune", "excludesrune", "eq_ignore_case", "ne_ignore_case",
    "hexcolor", "rgb", "rgba", "hsl", "hsla", "cmyk", "iscolor", "mac", "luhn_checksum", "credit_card", "isbn", "isbn10", "isbn13",
    "issn", "ssn", "ein", "cve", "urn_rfc2141", "urn_rfc8141", "cron", "origin", "hostname_port", "dns_rfc1035_label", "mongodb_connection_string", "bic",
    "bic_iso_9362_2014", "eth_addr", "btc_addr", "btc_addr_bech32", "spicedb",
    "iso3166_1_alpha2", "iso3166_1_alpha2_eu", "iso3166_1_alpha3", "iso3166_1_alpha3_eu", "iso3166_1_alpha_numeric",
    "iso3166_1_alpha_numeric_eu", "country_code", "eu_country_code", "iso3166_2", "iso4217", "iso4217_numeric",
    "postcode_iso3166_alpha2", "postcode_iso3166_alpha2_field", "eth_addr_checksum", "timezone", "bcp47_language_tag", "bcp47_strict_language_tag", "fieldcontains",
    "fieldexcludes", "isdefault", "ip_addr", "ip4_addr", "ip6_addr", "tcp_addr", "tcp4_addr", "tcp6_addr", "udp_addr",
    "udp4_addr", "udp6_addr", "unix_addr", "validateFn", "file", "filepath", "dir", "dirpath", "uds_exists", "image", "mimetype",
} | CONDITIONALS
# File-system rules measure the operating system, so the timing harness skips
# them, as benchmarkCaptured does.
UNTIMED_RULES = {"file", "filepath", "dir", "dirpath", "uds_exists", "image", "mimetype"}
SCOPES = {
    "required": "Supported scalars, times, slices, maps, pointers and ordinary value structs. Times use Go's zero value. Slices and maps must be non-nil; empty ones pass. A value struct needs one present field, as with WithRequiredStructEnabled.",
    "min": "Numeric, exact duration, or rune/slice/map length bounds. No time.Time.",
    "max": "Numeric, exact duration, or rune/slice/map length bounds. No time.Time.",
    "len": "Numeric equality or rune/slice/map length. Each invalid UTF-8 byte counts as one rune.",
    "gt": "Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time.",
    "gte": "Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time.",
    "lt": "Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time.",
    "lte": "Numeric or rune/slice/map length comparison; time.Time without a bound compares with current UTC wall time.",
    "eq": "Supported scalar equality; length for slices and maps.",
    "ne": "Supported scalar inequality; length for slices and maps.",
    "eqfield": "Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality.",
    "nefield": "Same-type scalar or time siblings, including pointers. Times compare instants, not Go struct equality.",
    "gtfield": "Same-type numeric, duration or time siblings. No string length comparison.",
    "gtefield": "Same-type numeric, duration or time siblings. No string length comparison.",
    "ltfield": "Same-type numeric, duration or time siblings. No string length comparison.",
    "ltefield": "Same-type numeric, duration or time siblings. No string length comparison.",
    "unique": "Scalar, struct or pointer slices and arrays; maps with scalar or scalar-pointer values. Pointer values are dereferenced; nil is distinct from zero. unique=Field on struct elements or a same-type scalar sibling. No dynamic values.",
    "dive": "Slices, fixed arrays and typed maps, including nested structs and pointers. Map keys use keys/endkeys. No dynamic-value assertions.",
    "keys": "Map key rules directly after dive; matching endkeys required. Keys: string, int, int64, time.Duration or bool.",
    "endkeys": "Ends map key rules. Value rules follow; key-only struct values still use their own tags.",
    "-": "Skips a field. No validation work is done for that field.",
    "oneof": "Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes.",
    "noneof": "Strings and integers. Integer alternatives must be decimal text the field type can hold. Test adapter translates whitespace/quoted alternatives to Velo pipes.",
    "oneofci": "Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes.",
    "noneofci": "Strings only, compared with strings.EqualFold. Test adapter translates whitespace/quoted alternatives to Velo pipes.",
    "hexadecimal": "go-playground's regular expression: an optional 0x or 0X prefix and hex digits.",
    "uuid4": "go-playground's regular expression: a lowercase version 4 UUID with the RFC variant.",
    "uuid4_rfc4122": "go-playground's regular expression: a version 4 UUID with the RFC variant, in either case.",
    "email": "go-playground's check: net/mail.ParseAddress and its email regular expression.",
    "http_url": "go-playground's check: a url value with the http or https scheme and a host.",
    "ipv4": "go-playground's check: net.ParseIP reads an IPv4 address; mapped IPv6 passes.",
    "ipv6": "go-playground's check: net.ParseIP reads an address that is not IPv4 or mapped IPv4.",
    "port": "Integers only; 1 to 65535.",
    "latitude": "Strings, integers and floats; same text grammar and range as go-playground. NaN fails.",
    "longitude": "Strings, integers and floats; same text grammar and range as go-playground. NaN fails.",
    "datetime": "Strings with a layout, checked by time.Parse. A tag without a layout is a generation error.",
    "date": "Velo Gregorian YYYY-MM-DD rule, checked by time.Parse.",
    "hex": "Velo nonempty ASCII hex digits. Upstream calls this hexadecimal.",
    "ascii_alnum": "Velo ASCII letters/digits rule; empty input passes.",
    "slug": "Velo lowercase ASCII letters/digits with single internal hyphens.",
    "finite": "Velo float64 finiteness rule.",
    "omitempty": "Zero scalars/times/arrays or nil slices/maps/pointers skip later checks. Non-nil scalar/time pointers and empty non-nil slices/maps stay present. A value struct with no present field is zero.",
    "omitzero": "Zero scalars/times/arrays, nil/zero scalar/time pointers and empty slices/maps skip later checks. A value struct with no present field is zero. No struct pointers.",
    "structonly": "Last rule of an ordinary struct or struct pointer. Velo checks no later rule and no nested field, but runs the struct-level rules.",
    "nostructlevel": "Last rule of an ordinary struct or struct pointer. Velo checks no later rule, no nested field, and no struct-level rule.",
    "omitnil": "Nil slices/maps/pointers skip later checks. Value scalars and value structs are unchanged.",
}
SCOPES.update({name: "Conditional presence on supported scalars, times, pointers, slices, arrays, maps or ordinary structs. Typed sibling/dot paths; non-nil empty slices/maps count as present; an array with any present element is present. No map index paths."
               for name in CONDITIONALS})
SCOPES.update({name: "Strings and non-nil string pointers. Same acceptance as go-playground; a differential fuzz test compares them."
               for name in ["url", "https_url", "uri", "json", "uuid", "uuid_rfc4122", "uuid3", "uuid5", "uuid3_rfc4122",
                            "uuid5_rfc4122", "ulid", "e164", "semver", "hostname", "hostname_rfc1123", "fqdn", "ip",
                            "cidr", "cidrv4", "cidrv6", "base64", "base64url", "base64rawurl", "base32", "html",
                            "html_encoded", "url_encoded", "datauri", "multibyte", "jwt", "md4", "md5", "sha256", "sha384",
                            "sha512", "ripemd128", "ripemd160", "tiger128", "tiger160", "tiger192", "mongodb",
                            "alphaspace", "alphanumspace", "hexcolor", "rgb", "rgba", "hsl", "hsla", "cmyk", "iscolor", "mac",
                            "credit_card", "isbn", "isbn10", "isbn13", "issn", "ssn", "ein", "cve",
                            "cron", "origin",
                            "hostname_port", "dns_rfc1035_label", "mongodb_connection_string", "bic", "bic_iso_9362_2014",
                            "eth_addr", "btc_addr", "btc_addr_bech32"]})
SCOPES["spicedb"] = "Strings and non-nil string pointers, with no argument, id, permission or type. Same acceptance as go-playground."
SCOPES["luhn_checksum"] = "Strings, non-nil string pointers and integers. Same acceptance as go-playground; negative integers fail."
SCOPES.update({name: "Strings and non-nil string pointers. Same code table as go-playground; a test compares the tables."
               for name in ["iso3166_1_alpha2", "iso3166_1_alpha2_eu", "iso3166_1_alpha3", "iso3166_1_alpha3_eu",
                            "iso3166_2", "iso4217"]})
SCOPES.update({name: "Strings, non-nil string pointers and integers. Same code table as go-playground; negative integers fail."
               for name in ["iso3166_1_alpha_numeric", "iso3166_1_alpha_numeric_eu", "country_code", "eu_country_code"]})
SCOPES["eth_addr_checksum"] = "Strings and non-nil string pointers. The ext module ports go-playground's code with the Keccak-256 of x/crypto."
SCOPES.update({name: "Strings and non-nil string pointers. The ext module calls go-urn, as go-playground does."
               for name in ["urn_rfc2141", "urn_rfc8141"]})
SCOPES.update({name: "Strings and non-nil string pointers. Calls the same net functions as go-playground; a differential fuzz test compares them."
               for name in ["ip_addr", "ip4_addr", "ip6_addr", "tcp_addr", "tcp4_addr", "tcp6_addr", "udp_addr", "udp4_addr",
                            "udp6_addr", "unix_addr"]})
SCOPES.update({name: "Strings and non-nil string pointers. The ext module ports go-playground's code with x/text and the go-playground IANA copy."
               for name in ["bcp47_language_tag", "bcp47_strict_language_tag"]})
SCOPES["json"] = "Strings, non-nil string pointers and byte slices. Same acceptance as go-playground; a differential fuzz test compares them."
SCOPES["boolean"] = "Strings, non-nil string pointers and bools. Same acceptance as go-playground; every bool passes."
SCOPES["number"] = "Strings, non-nil string pointers, integers and floats. Same acceptance as go-playground; every number passes."
SCOPES["numeric"] = SCOPES["number"]
SCOPES["timezone"] = "Strings and non-nil string pointers. Calls time.LoadLocation, as go-playground does."
SCOPES.update({name: "Strings and non-nil string pointers, with a typed string field path. Same acceptance as go-playground."
               for name in ["fieldcontains", "fieldexcludes"]})
SCOPES["isdefault"] = "Scalars, times, pointers, slices, arrays, maps and ordinary structs. Uses the conditional presence test; float -0 counts as zero."
SCOPES["iso4217_numeric"] = "Integers. Same code table as go-playground; negative integers fail."
SCOPES["postcode_iso3166_alpha2"] = "Strings and non-nil string pointers, with a country that has a pattern. Same regular expression as go-playground."
SCOPES["postcode_iso3166_alpha2_field"] = "Strings and non-nil string pointers, with a string country field path. Same regular expression as go-playground."
SCOPES.update({name: "Strings and non-nil string pointers, with one literal character other than U+FFFD. Same acceptance as go-playground."
               for name in ["containsrune", "excludesrune"]})
SCOPES.update({name: "Strings and non-nil string pointers, with a literal argument. Compares with strings.EqualFold, as go-playground does."
               for name in ["eq_ignore_case", "ne_ignore_case"]})
SCOPES["validateFn"] = ("Values of a declared named type and pointers to them. Calls a method without arguments that returns bool "
                        "or error; the error text is not kept. A nil pointer fails the rule when it is first. A generated method name fails generation.")
SCOPES.update({name: "Strings and non-nil string pointers. Calls os.Stat, as go-playground does; a differential fuzz test compares them."
               for name in ["file", "filepath", "dir", "dirpath", "uds_exists"]})
SCOPES["image"] = "Strings and non-nil string pointers. The ext module detects the file type with mimetype, as go-playground does."
SCOPES["mimetype"] = ("Strings and non-nil string pointers, with a type/subtype or type/* argument. The ext module detects the file "
                      "type with mimetype, as go-playground does. An argument without a subtype fails generation.")
SCOPES["excluded_without"] += " One sibling field only."
SCOPES["skip_unless"] += " Same presence check as required_if; later rules still run."
SCOPES.update({name: "Scalars, times, slices, arrays and maps through a typed ordinary struct/pointer path to a field of the same basic type. Collections compare lengths. Nil paths fail; necsfield passes. No bool ordering, dynamic paths or missing fields."
               for name in ("eqcsfield", "necsfield", "gtcsfield", "gtecsfield", "ltcsfield", "ltecsfield")})


FULL_PATTERN = "^BenchmarkUpstream(Rules|Core|Structs|Durations|Conditionals|Maps|Times)$"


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


def feature_blocker(reason):
    if reason.startswith("time.Time:"):
        return "time.Time"
    if "unsupported kind: map" in reason:
        return "Maps and map traversal"
    if "unsupported map key type" in reason:
        return "Additional map key types"
    if "named and sized map key types are not supported" in reason:
        return "Named and sized map key types"
    if "nil interface" in reason or "unsupported field type any" in reason or "unique requires scalar or scalar-pointer map values" in reason:
        return "Dynamic values and map uniqueness"
    if match := re.search(r"captured type (\w+)", reason):
        return "Unsigned integers" if match[1].startswith("uint") else "Scalar type " + match[1]
    if match := re.search(r'unknown rule "([^"]+)"', reason):
        name = match[1]
        if name.startswith(("required_", "excluded_")) or name == "skip_unless":
            return "Conditional required/excluded rules"
        return name
    if "required is not supported on a value struct" in reason:
        return "Required value structs"
    if "OR alternative" in reason:
        return "OR assertions"
    if "cross-struct or dynamic sibling" in reason or "csfield" in reason:
        return "Cross-struct sibling checks"
    if reason == "custom validator registration":
        return "Custom validators"
    if reason == "custom type, struct callback, or registered struct rule":
        return "Custom type functions other than driver.Valuer"
    return None


def blocked(record):
    """Report whether an entry is excluded for a missing feature."""
    return not record["imported"] and not record.get("rejected") and not record.get("not_applicable")


def feature_priorities(records):
    groups = {}
    for record in records:
        if not blocked(record):
            continue
        if not (name := feature_blocker(record["reason"])):
            raise ValueError(f"No feature family for blocked entry {record['id']}: {record['reason']}")
        groups.setdefault(name, []).append(record)
    rows = []
    for name, entries in groups.items():
        counts = Counter(r["source"] for r in entries)
        rows.append({"feature": name, "blocked_entries": len(entries),
                     "original_calls": counts["var"] + counts["struct"],
                     "complete_structs": counts["struct"],
                     "derived_entries": counts["field"] + counts["rule"],
                     "source_functions": len({r["function"] for r in entries}),
                     "case_ids": [r["id"] for r in entries]})
    return sorted(rows, key=lambda r: (-r["blocked_entries"], -r["original_calls"], r["feature"]))


def history_rows(path):
    """Return progress rows from an earlier matrix for stages without saved reports."""
    rows, inside = [], False
    for line in Path(path).read_text().splitlines():
        if line == "## Feature progress":
            inside = True
        elif inside and line.startswith("#"):
            break
        elif inside and line.startswith("| ") and not line.startswith("| Stage "):
            rows.append(line)
    return rows


# go-playground's TestPostCodeByIso3166Alpha2 ranges over a Go map. Reports
# saved before the importer numbered its runs by tag and value can give the
# same inputs other run numbers, so these IDs are compared by count.
RENUMBERED = ("TestPostCodeByIso3166Alpha2:14872:",)


def renumbered(case_id):
    return case_id.startswith(RENUMBERED)


def milestone_counts(previous, current, label, path, removal=None):
    ids = {r["id"] for r in current}
    old = {r["id"] for r in previous}
    removed = sorted(i for i in old - ids if not renumbered(i))
    # A stage can remove cases only with a reason, so a lost case cannot pass unseen.
    if removed and removal is None or sum(map(renumbered, ids)) < sum(map(renumbered, old)):
        raise ValueError(f"Milestone drops runnable cases: {label}")
    new = [r for r in current if r["id"] not in old and not renumbered(r["id"])] if previous else []
    return {"label": label, "report": path, "report_sha256": hashlib.sha256(Path(path).read_bytes()).hexdigest(), "runnable_cases": len(current),
            "case_sources": dict(Counter(r["source"] for r in current)),
            "added_cases": len(new), "added_sources": dict(Counter(r["source"] for r in new)),
            "added_case_ids": [r["id"] for r in new],
            "removed_cases": len(removed), "removed_case_ids": removed, "removal": removal or ""}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--bench", required=True)
    parser.add_argument("--cases", required=True)
    parser.add_argument("--environment", required=True)
    parser.add_argument("--baseline-cover", required=True)
    parser.add_argument("--added-cover", required=True)
    parser.add_argument("--output", required=True)
    parser.add_argument("--date", required=True)
    parser.add_argument("--milestone", nargs=2, action="append", default=[], metavar=("LABEL", "REPORT"))
    parser.add_argument("--current-label", default="Current")
    parser.add_argument("--history", help="earlier matrix whose progress rows are kept")
    parser.add_argument("--removal", nargs=2, action="append", default=[], metavar=("LABEL", "REASON"),
                        help="stage that removes runnable cases on purpose, and why")
    args = parser.parse_args()
    environment = read_json(args.environment)
    if environment.get("pattern", FULL_PATTERN) != FULL_PATTERN or environment["samples"] != 5:
        raise ValueError("The matrix needs a full timing run with five samples")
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
        if r.get("contract"):
            if not r["issues_equal"]:
                raise ValueError(f"Contract case differs from its peer configuration: {r['id']}")
            continue
        if r["velo_accepted"] != r["expected"] and not r.get("difference"):
            raise ValueError(f"Unclassified acceptance difference: {r['id']}")
        if r["velo_accepted"] == r["expected"] and not r["issues_equal"] and not r.get("issue_difference"):
            raise ValueError(f"Unclassified issue difference: {r['id']}")
    imported = Counter(r["rule"] for r in results if r["source"] != "struct")
    excluded = Counter(r["rule"] for r in inventory["records"] if blocked(r) and r["source"] != "struct")
    rejected = Counter(r["rule"] for r in inventory["records"] if r.get("rejected") and r["source"] != "struct")
    rejections = [r for r in inventory["records"] if r.get("rejected")]
    not_applicable = [r for r in inventory["records"] if r.get("not_applicable")]
    contracts = Counter(r["contract"] for r in results if r.get("contract"))
    differences = Counter(r["rule"] for r in results if r["source"] != "struct" and (r.get("difference") or r.get("issue_difference")))
    by_function = Counter(r["function"] for r in results)
    sources = Counter(r["source"] for r in results)
    tracked = Counter(r["source"] for r in inventory["records"])
    calls = read_json(MODULE / "testdata" / "captures.json")
    captured_functions = {r["function"] for r in calls["calls"] if r["function"] in inventory["test_functions"]}
    source_counts = {fn: Counter(r["source"] for r in results if r["function"] == fn) for fn in inventory["test_functions"]}
    rows = []
    for rule in sorted(set(inventory["rules"]) | NATIVE):
        native = rule if rule in NATIVE else ""
        upstream = rule in inventory["rules"]
        if not native:
            status, scope = "Unsupported", "Velo rejects this assertion or control feature."
        elif not upstream:
            status = "Velo rule / different upstream name"
            scope = SCOPES.get(rule, "Documented Velo rule.")
        else:
            status = "Supported subset"
            scope = SCOPES.get(rule, "Strings and non-nil string pointers. See the Velo contract.")
        benchmarks = {}
        for state in ("valid", "invalid"):
            for mode in ("Check", "AllIssues"):
                group = "Conditionals" if rule in CONDITIONALS else "Rules"
                pair = sample_pair(samples, f"BenchmarkUpstream{group}/{rule}/{state}/{mode}")
                if pair:
                    benchmarks[f"{state}/{mode}"] = pair
        rows.append({
            "upstream_rule": rule, "velo_rule": native, "status": status, "scope": scope,
            "imported_cases": imported[rule], "excluded_extracted_cases": excluded[rule], "rejection_checks": rejected[rule],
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
    durations = []
    for name in sorted({n.removeprefix("BenchmarkUpstreamDurations/").rsplit("/", 1)[0]
                        for n in samples if n.startswith("BenchmarkUpstreamDurations/")}):
        pair = sample_pair(samples, "BenchmarkUpstreamDurations/" + name)
        if pair:
            durations.append({"name": name, **pair})
    conditionals = []
    for name in sorted({n.removeprefix("BenchmarkUpstreamConditionals/").rsplit("/", 1)[0]
                        for n in samples if n.startswith("BenchmarkUpstreamConditionals/")}):
        pair = sample_pair(samples, "BenchmarkUpstreamConditionals/" + name)
        if pair:
            conditionals.append({"name": name, **pair})
    map_timings = []
    for name in sorted({n.removeprefix("BenchmarkUpstreamMaps/").rsplit("/", 1)[0]
                        for n in samples if n.startswith("BenchmarkUpstreamMaps/")}):
        pair = sample_pair(samples, "BenchmarkUpstreamMaps/" + name)
        if pair:
            map_timings.append({"name": name, **pair})
    time_timings = []
    for name in sorted({n.removeprefix("BenchmarkUpstreamTimes/").rsplit("/", 1)[0]
                        for n in samples if n.startswith("BenchmarkUpstreamTimes/")}):
        pair = sample_pair(samples, "BenchmarkUpstreamTimes/" + name)
        if pair:
            time_timings.append({"name": name, **pair})
    milestones, previous, removals = [], [], dict(args.removal)
    for label, path in args.milestone:
        current = read_json(path)
        milestones.append(milestone_counts(previous, current, label, path, removals.get(label)))
        previous = current
    milestones.append(milestone_counts(previous, results, args.current_label, args.cases, removals.get(args.current_label)))
    unused = set(removals) - {s["label"] for s in milestones if s["removed_cases"]}
    if unused:
        raise ValueError(f"Removal for a stage that removes no cases: {', '.join(sorted(unused))}")
    previous_ids = {r["id"] for r in previous}
    conditional_gains = []
    for rule in sorted(CONDITIONALS):
        added = [r for r in results if previous and r["id"] not in previous_ids and r["rule"] == rule and r.get("context")]
        counts = Counter(r["source"] for r in added)
        conditional_gains.append({"rule": rule, "added_fields": counts["field"], "added_rules": counts["rule"],
                                  "added_case_ids": [r["id"] for r in added]})
    map_added = [r for r in results if previous and r["id"] not in previous_ids and r.get("maps")]
    map_gains = []
    for rule in sorted({r["rule"] for r in map_added if r["source"] != "struct"}):
        entries = [r for r in map_added if r["rule"] == rule]
        map_gains.append({"rule": rule, "sources": dict(Counter(r["source"] for r in entries)),
                          "case_ids": [r["id"] for r in entries]})
    priorities = feature_priorities(inventory["records"])
    time_added = [r for r in results if previous and r["id"] not in previous_ids and r.get("times")]
    time_gains = []
    for rule in sorted({r["rule"] for r in time_added if r["source"] != "struct"}):
        entries = [r for r in time_added if r["rule"] == rule]
        time_gains.append({"rule": rule, "sources": dict(Counter(r["source"] for r in entries)),
                           "case_ids": [r["id"] for r in entries]})
    benchmark_groups = {}
    for r in results:
        if r.get("difference") or r.get("contract") or not r["issues_equal"] or r["rule"] in UNTIMED_RULES:
            continue
        group = "Structs" if r["source"] == "struct" else "Maps" if r.get("maps") else "Times" if r.get("times") else "Conditionals" if r.get("context") else "Durations" if "time.Duration" in r["kind"] else "Rules"
        name = r["function"] if group == "Structs" else r["rule"]
        state = "valid" if r["expected"] else "invalid"
        key = f"BenchmarkUpstream{group}/{name}/{state}"
        benchmark_groups.setdefault(key, []).append(r["id"])
    for key in benchmark_groups:
        for mode in ("Check", "AllIssues"):
            if not sample_pair(samples, key + "/" + mode):
                raise ValueError(f"Missing timing for equivalent case group: {key}/{mode}")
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
        "contract_cases": dict(contracts),
        "rejection_checks": len(rejections),
        "rejection_reasons": dict(Counter(r["reason"] for r in rejections)),
        "not_applicable_reasons": dict(Counter(r["not_applicable"] for r in not_applicable)),
        "rejection_case_ids": [r["id"] for r in rejections],
        "issue_differences": [r for r in results if r.get("issue_difference")],
        "rules": rows, "core": core, "structs": structs, "durations": durations, "conditionals": conditionals, "maps": map_timings, "times": time_timings,
        "time_cases": sum(bool(r.get("times")) for r in results),
        "clock_rebased_cases": sum(bool(r.get("clock_rebased")) for r in results),
        "time_gains": time_gains,
        "added_time_sources": dict(Counter(r["source"] for r in time_added)),
        "map_cases": sum(bool(r.get("maps")) for r in results),
        "map_gains": map_gains,
        "added_map_sources": dict(Counter(r["source"] for r in map_added)),
        "conditional_context_cases": sum(bool(r.get("context")) and any(part.split("=")[0] in CONDITIONALS for part in r["tag"].split(",")) for r in results),
        "typed_context_cases": sum(bool(r.get("context")) for r in results),
        "conditional_gains": conditional_gains,
        "feature_milestones": milestones, "feature_priorities": priorities,
        "benchmark_case_ids": benchmark_groups,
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
        f"| Field groups | {sources['field']} | {tracked['field']} | Captured field value and full field tag; peer field API or a typed conditional projection. |",
        f"| Individual rules | {sources['rule']} | {tracked['rule']} | One rule from a combined tag, with the captured value and source tag retained. |",
        "",
        "Field groups and individual rules are derived assertions. Their peer expectations are recorded separately during capture. "
        "They do not establish support for the original combined tag or complete struct. "
        "Unsupported complete cases remain blocked in the inventory even when their individual rules can run. "
        "These counts do not claim complete upstream compatibility.",
        f"The {report['conditional_context_cases']} conditional projections retain typed sibling values. "
        "Only the target field's projected tag is active in that separate struct. Its peer expectation is captured independently. "
        "The JSON report marks these entries with context=true; they remain derived cases.",
        "",
        f"The {report['map_cases']} map cases keep declared key/value types, nil state and entries. "
        "Maps use a separate timing group, including conditional projections that contain maps. "
        "Complete structs stay in the struct table.",
        "",
        f"The {report['time_cases']} time cases keep typed time values and pointers. "
        f"{report['clock_rebased_cases']} cases use an explicit clock replay offset. "
        "The time table includes conditional and nested-path projections. Complete structs and map cases keep their existing tables.",
        "",
        f"**{len(results) - len(report['acceptance_differences']) - sum(contracts.values())} runnable cases agree on acceptance.** "
        f"{len(report['acceptance_differences'])} cases have fixed acceptance differences. "
        f"{sum(contracts.values())} cases belong to fixed contract classes. They must equal go-playground in the configuration that the Velo contract follows. "
        f"{len(rejections)} further inputs are generation checks: Velo must reject the model, because go-playground panics or because the Velo contract rejects the input. "
        "Rejection checks are not runnable cases. "
        f"{len(not_applicable)} entries are not applicable, because they have no Velo form. "
        f"{len(report['issue_differences'])} further cases have fixed error-list differences. "
        "A new difference fails the tests. There are also 29 local core cases, outside these counts.",
        "",
        "## Method",
        "",
        "The capture command reads the upstream module from the Go module cache. "
        "The manifest and go.sum pin the module version and module checksum. "
        "The capture command copies the module to a temporary directory and instruments validation calls in the main test file. "
        "The original assertions, input evaluation order and expected panics remain active. "
        "The upstream suite must pass before a capture is saved. The input values are frozen after each validation call. "
        "The saved capture pins its own checksum, source manifest and recorder code. "
        "Normal generation reads this frozen evidence; it does not repeat filesystem or socket tests. "
        "Reflection occurs in the test-only recorder, peer adapter and peer library. Velo uses generated typed models.",
        "",
        "Time captures save nanoseconds, Go zero state, and observed zone offsets. Monotonic readings are not serialized. "
        "Native fixture tests cover monotonic comparisons; replayed timings use wall instants. Stable cases replay their saved instants. "
        "The capture records a UTC origin. Clock-dependent cases shift each nonzero time by the difference between one process origin and the capture origin. "
        "Go zero values stay zero. Both engines use the same shifted inputs. Source values and the origin remain in the pinned capture. "
        "The correctness report marks clock_rebased=true. Rebase work occurs before testing and timing; validation clock reads remain timed. "
        "Derived nested-path projections retain the referenced sibling fields. Their peer expectation is captured independently with only the target tag active. "
        "They do not establish support for the original combined struct or unused sibling members.",
        "",
        "Velo reports map issues in ascending key order, with key checks before value checks. "
        "The peer uses Go map iteration order. The adapter normalizes peer map entry order and JSON Pointer paths before comparing diagnostics. "
        "It retains declared field order and the order of issues within an entry. "
        "The case report marks peer_map_order_normalized=true. First-error comparison for maps uses this normalized order. "
        "Typed namespace lookup metadata is built in the test harness before timing. Peer issue sorting and conversion occur only in the comparison, outside AllIssues timing. "
        "Velo IsValid uses unsorted iteration because it returns only acceptance.",
        "",
        "The importer attempts complete structs, variable calls, field groups and isolated rules. "
        "It rejects unsupported types, rules, OR alternatives that Velo cannot keep unchanged, and APIs with a reason. "
        "It does not strip unsupported assertions to make a complete struct appear compatible. "
        "The importer ports the custom validators of the upstream tests to func rules. "
        "go-playground aliases, custom validators that read go-playground metadata, and custom type functions other than driver.Valuer are not applicable. "
        "Partial/filtered struct APIs, untyped nil values, invalid-value errors and expected panics are not applicable. "
        "Whole-struct acceptance preserves the recorded required-struct option. "
        "Independent field/rule checks use Var or VarWithValue and preserve sibling values. "
        "Conditional field/rule projections use Struct on the same typed sibling context in both engines. "
        "Repeated source calls and repeated field values are retained; these are execution scenarios, not unique values.",
        "",
        "Complete upstream structs have a separate timing table by source function. "
        "Individual rule groups use variable calls and derived field/rule cases. "
        "Duration rule timings use a separate table; they are excluded from the other rule groups. "
        "Conditional projections also have a separate timing table. "
        "Map cases have a separate table; its conditional cases retain their sibling context. "
        "Time cases also have a separate table, including typed nested-path context. "
        "Preparation and cache warm-up occur before timing. Cases rotate within each rule and state. "
        "Both engines use the same shared inputs. Acceptance or issue differences are excluded from timing. "
        "Check compares boolean acceptance through Velo IsValid; the peer still constructs its normal errors on failure. "
        "AllIssues compares identical normalized issue lists before timing. Velo calls ValidateAll, and the peer returns its normal errors; peer error creation is included, and the conversion to Velo issues is not. "
        "The harness includes a case selection and dispatch cost. These ratios compare APIs, not isolated predicate instructions. "
        "No JSON decoding, generation, I/O or compilation is timed.",
        "The JSON file that the builder writes next to this report records the case IDs in each timing group. "
        "Compare performance across revisions only when those input groups match. Adding support can change a group's input mix.",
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
        "all Velo result modes and first-error order. "
        "The empty case measures an API call with no field assertions. It cannot predict complete-request speed.",
        "",
        "| Core case | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
        "|---|---:|---:|---:|---:|",
    ]
    for r in core:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    progress = ["## Feature progress", "",
                "Added counts compare stable case IDs with the previous saved report. "
                "Original calls are Var/VarWithValue or complete Struct calls. Field/rule projections stay separate.", "",
                "| Stage | Runnable | Var / struct / field / rule | Added | Added original calls | Added complete structs |",
                "|---|---:|---|---:|---:|---:|"]
    history = history_rows(args.history) if args.history else []
    progress += history
    recorded = {row.split("|")[1].strip() for row in history}
    for stage in milestones:
        if stage["label"] in recorded:
            continue
        c, a = stage["case_sources"], stage["added_sources"]
        progress.append(f"| {stage['label']} | {stage['runnable_cases']} | "
                        f"{c.get('var', 0)} / {c.get('struct', 0)} / {c.get('field', 0)} / {c.get('rule', 0)} | "
                        f"{stage['added_cases']} | {a.get('var', 0) + a.get('struct', 0)} | {a.get('struct', 0)} |")
    removed = [s for s in milestones if s["removed_cases"]]
    if removed:
        progress += ["", *(f"{s['label']} removes {s['removed_cases']} runnable cases. {s['removal']}" for s in removed)]
    if time_gains:
        progress += ["", "### Time rule gains", "",
                     "These counts compare this report with the last saved milestone. Complete structs appear in the totals above. "
                     "Derived entries retain their projected tag and are grouped by its first rule.", "",
                     "| Rule | Added variable calls | Added field groups | Added isolated rules |",
                     "|---|---:|---:|---:|"]
        for r in sorted(time_gains, key=lambda r: (-sum(r["sources"].values()), r["rule"])):
            c = r["sources"]
            progress.append(f"| {r['rule']} | {c.get('var', 0)} | {c.get('field', 0)} | {c.get('rule', 0)} |")
    elif map_gains:
        progress += ["", "### Map rule gains", "",
                     "These counts compare this report with the last saved milestone. "
                     "Complete structs appear in the progress totals above. They can contain several rules. "
                     "Derived entries keep the complete projected tag, and the table groups them by its first rule.", "",
                     "| Rule | Added variable calls | Added field groups | Added isolated rules |",
                     "|---|---:|---:|---:|"]
        for r in sorted(map_gains, key=lambda r: (-sum(r["sources"].values()), r["rule"])):
            c = r["sources"]
            progress.append(f"| {r['rule']} | {c.get('var', 0)} | {c.get('field', 0)} | {c.get('rule', 0)} |")
    elif previous and any(r["added_case_ids"] for r in conditional_gains):
        progress += ["", "### Conditional rule gains", "",
                     "Added derived cases compare this report with the last saved milestone. "
                     "Complete structs appear in the feature progress totals above; they can contain several rules.", "",
                     "| Rule | Added field groups | Added isolated rules |",
                     "|---|---:|---:|"]
        for r in sorted(conditional_gains, key=lambda r: (-(r["added_fields"] + r["added_rules"]), r["rule"])):
            progress.append(f"| {r['rule']} | {r['added_fields']} | {r['added_rules']} |")
    progress += ["", "## Missing-feature priorities", ""]
    if not priorities:
        progress += ["No inventory entry is blocked. Each entry is a runnable case, a generation check, or not applicable. "
                     "The inventory retains each reason. Native implementations must keep generation errors for unsupported assertions.", ""]
    else:
        progress += ["This table counts the first recorded blocker for each entry. "
                     "Removing it can reveal another blocker, so these counts are candidates, not guaranteed unlocks. "
                     "Families such as conditional rules contain several validations. "
                     "The table ranks by blocked entries and shows original calls and complete structs separately. "
                     "Generation checks and not-applicable entries are outside this feature ranking. "
                     "The inventory retains each reason. Native implementations must keep generation errors for unsupported assertions.", "",
                     "| Feature or family | Blocked entries | Original calls | Complete structs | Derived entries | Source functions |",
                     "|---|---:|---:|---:|---:|---:|"]
        for r in priorities[:15]:
            progress.append(f"| {r['feature']} | {r['blocked_entries']} | {r['original_calls']} | "
                            f"{r['complete_structs']} | {r['derived_entries']} | {r['source_functions']} |")
        progress += [""]
    offset = text.index("## Method")
    text[offset:offset] = progress
    text += ["", "## Complete upstream structs", "",
             "Each row groups complete captured struct inputs from one source function and acceptance state. "
             "All assertions must transfer, and both engines must return the same normalized issue list. "
             "The Check result measures acceptance. AllIssues times the Velo issues and the peer errors, without peer issue conversion.", "",
             "| Source function / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
             "|---|---:|---:|---:|---:|"]
    for r in structs:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += ["", "## Duration rules", "",
             "These rows contain only scalar or scalar-pointer time.Duration inputs. "
             "Bounds use exact integer nanoseconds. Complete structs that contain duration fields are in the struct table. "
             "Preparation, duration parsing and generation are outside timing.", "",
             "| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
             "|---|---:|---:|---:|---:|"]
    for r in durations:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += ["", "## Conditional required/excluded rules", "",
             "These rows use derived fields or isolated rules with captured sibling context. "
             "Each group retains the full projected tag and is named by its first rule. "
             "Complete structs that contain these rules are in the struct table. "
             "Generation emits typed conditions; parameter parsing and field lookup are outside Velo timing. "
             "The peer resolves conditions through its normal struct API.", "",
             "| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
             "|---|---:|---:|---:|---:|"]
    for r in conditionals:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += ["", "## Map rules and traversal", "",
             "These rows use map variable calls, field groups, isolated rules, or conditional projections with map context. "
             "They retain the full tag and are named by its first rule. Dive groups can include length checks and key/value rules. "
             "Complete structs that contain maps are in the struct table. "
             "Native AllIssues includes sorted key traversal. Peer AllIssues returns the peer errors in map iteration order; issue sorting and conversion are not timed. "
             "Lookup metadata and preparation are outside timing. Both engines rotate over the same inputs.", "",
             "| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
             "|---|---:|---:|---:|---:|"]
    for r in map_timings:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += ["", "## Time values and comparisons", "",
             "These rows contain time variable calls, field groups, isolated rules, or typed sibling/path projections. "
             "They retain the full tag and are named by its first rule; some groups include container checks or several assertions. "
             "Complete structs and maps that contain times have separate tables. "
             "Time comparisons use instants and Go monotonic comparison rules. Current-time rules include UTC clock reads. "
             "Clock replay and input preparation occur before timing. Both engines rotate over the same inputs.", "",
             "| Rule / state / mode | Velo ns/op | Peer ns/op | Peer / Velo | Reported allocs/op Velo / peer |",
             "|---|---:|---:|---:|---:|"]
    for r in time_timings:
        text.append(f"| {r['name']} | {r['velo']['ns']:.2f} | {r['peer']['ns']:.2f} | {ratio(r)} | {r['velo']['allocs']:g} / {r['peer']['allocs']:g} |")
    text += [
        "", "## Rule matrix", "",
        "A supported subset describes Velo's model and rule scope. Duration, conditional, map and time timings have separate tables above. "
        "Agreement on replayed values does not prove complete semantic equivalence. "
        "Velo's own contract remains authoritative. Unsupported rules have no Velo speed result. "
        "File-system rules (" + ", ".join(f"`{r}`" for r in sorted(UNTIMED_RULES)) + ") read the file system, so they are not timed.",
        "",
        "| Upstream rule | Velo rule | Support | Run / rejected / blocked entries | Difference cases | Check valid / invalid | AllIssues valid / invalid | Scope |",
        "|---|---|---|---:|---:|---:|---:|---|",
    ]
    for r in rows:
        b = r["benchmarks"]
        text.append(f"| {r['upstream_rule']} | {r['velo_rule'] or '—'} | {r['status']} | {r['imported_cases']} / {r['rejection_checks']} / {r['excluded_extracted_cases']} | "
                    f"{r['difference_cases']} | {ratio(b.get('valid/Check'))} / {ratio(b.get('invalid/Check'))} | "
                    f"{ratio(b.get('valid/AllIssues'))} / {ratio(b.get('invalid/AllIssues'))} | {r['scope']} |")
    text += ["", "## Fixed contract differences", "",
             "| Source case | Reason | Velo / peer acceptance |", "|---|---|---|"]
    for r in report["acceptance_differences"]:
        text.append(f"| {r['id']} | {r['difference']['reason']} | {r['velo_accepted']} / {r['expected']} |")
    for r in report["issue_differences"]:
        text.append(f"| {r['id']} | {r['issue_difference']} | Both reject; issue lists differ |")
    text += ["", "## Fixed contract classes", "",
             "go-playground has an option or an API path that changes the outcome of these cases. "
             "Velo follows one configuration. The tests compare Velo with go-playground in that configuration and require identical issue lists. "
             "These cases are not timed.", "",
             "| Class | Cases | Velo contract | Peer configuration |", "|---|---:|---|---|",
             f"| legacy_required | {contracts['legacy_required']} | Velo checks required on a value struct. | Struct or Var with WithRequiredStructEnabled. |",
             f"| var_struct | {contracts['var_struct']} | Velo checks the rules of a struct value. go-playground Var skips them. | Struct on the model, which keeps the original tag. |",
             "", "## Generation rejection checks", "",
             "Velo must reject these inputs when it generates the model. A test generates each model again and requires the same error. "
             "go-playground panics on some inputs. For the others, go-playground gives a runtime result that the Velo contract does not accept.", "",
             "| Reason | Inputs |", "|---|---:|"]
    for reason, count in sorted(report["rejection_reasons"].items(), key=lambda item: (-item[1], item[0])):
        text.append(f"| {reason} | {count} |")
    text += ["", "## Not applicable entries", "",
             "These entries have no Velo form. Velo checks a typed struct model with generated methods. "
             "The entries are not runnable cases and not feature gaps.", "",
             "| Reason | Entries |", "|---|---:|"]
    for reason, count in sorted(report["not_applicable_reasons"].items(), key=lambda item: (-item[1], item[0])):
        text.append(f"| {reason} | {count} |")
    text += [
        "",
        "Local core tests also check empty slices and invalid UTF-8 lengths. "
        "They require Velo to report both failures for a field with failing len and alpha rules; the peer reports the first.",
        "", "## Runtime statement coverage", "",
        f"The existing root tests cover **{cov['baseline_percent']:.2f}%** of runtime statements. "
        f"The union with the new upstream and core tests covers **{cov['combined_percent']:.2f}%** "
        f"({cov['added_statements']} additional statements out of {cov['statements']}). "
        "Both profiles instrument the same Velo runtime package. The importer, generated wrappers and generator are outside this percentage. "
        "New input and contract coverage can add value even when the same statements were already covered.",
        "", "## Next optimization candidates", "",
        "The rows below have the largest Velo AllIssues time across both valid and invalid inputs in the core, rule, duration, conditional, map and time groups. "
        "Use them to select a profile target. Confirm the application input mix before changing a helper. "
        "Keep the replayed cases, fixed differences and mode parity checks as correctness gates.",
        "",
        "| Timing group / rule / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |",
        "|---|---:|---:|---:|---|",
    ]
    candidates = [(f"{'Conditionals' if r['upstream_rule'] in CONDITIONALS else 'Rules'}/{r['upstream_rule']}/{name}", pair)
                  for r in rows for name, pair in r["benchmarks"].items() if name.endswith("/AllIssues")]
    candidates += [("Core/" + r["name"] + "/AllIssues", r) for r in core]
    for group, timings in (("Durations", durations), ("Maps", map_timings), ("Times", time_timings)):
        candidates += [(group + "/" + r["name"], r)
                       for r in timings if r["name"].endswith("/AllIssues")]
    for name, b in sorted(candidates, key=lambda item: item[1]["velo"]["ns"], reverse=True)[:8]:
        text.append(f"| {name} | {b['velo']['ns']:.2f} | {ratio(b)} | {b['velo']['allocs']:g} | {b['sample_ranges_overlap']} |")
    text += ["", "Complete struct groups can run several validations per input. Their slowest AllIssues groups appear below. "
             "Use the captured inputs and a profile to identify the rule or traversal that costs most.", "",
             "| Struct group / state / mode | Velo ns/op | Peer / Velo | Velo reported allocs/op | Sample ranges overlap |",
             "|---|---:|---:|---:|---|"]
    for b in sorted((r for r in structs if r["name"].endswith("/AllIssues")),
                    key=lambda r: r["velo"]["ns"], reverse=True)[:8]:
        text.append(f"| {b['name']} | {b['velo']['ns']:.2f} | {ratio(b)} | {b['velo']['allocs']:g} | {b['sample_ranges_overlap']} |")
    text += [
        "", "## Reproduce", "",
        "Run correctness first in benchmarks/validator:", "", "```sh",
        "# After changing the source pin or recorder:",
        "go run ./cmd/upstream-capture",
        "# Normal deterministic generation:",
        "go generate ./...",
        "sh ../../scripts/check.sh benchmarks/validator",
        "FUZZ=Upstream FUZZTIME=60s sh ../../scripts/fuzz.sh benchmarks/validator",
        "VELO_UPSTREAM_REPORT=/tmp/upstream-cases.json go test -run '^TestUpstream' \\",
        "  -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-added.cover .",
        "```", "", "Then run the baseline coverage and timing from the repository root:", "", "```sh",
        "go test -coverpkg github.com/happytoolin/velo -coverprofile /tmp/upstream-baseline.cover .",
        "sh scripts/bench-upstream.sh /tmp/upstream-bench.txt",
        "python3 scripts/bench-summary.py /tmp/upstream-bench.txt",
        "python3 scripts/build-upstream-matrix.py --bench /tmp/upstream-bench.json \\",
        "  --environment /tmp/upstream-bench.environment.json \\",
        "  --cases /tmp/upstream-cases.json --baseline-cover /tmp/upstream-baseline.cover \\",
        "  --added-cover /tmp/upstream-added.cover --output /tmp/upstream-matrix.md \\",
        *(f"  --milestone {shlex.quote(label)} {shlex.quote(path)} \\" for label, path in args.milestone),
        *([f"  --history {shlex.quote(args.history)} \\"] if args.history else []),
        *(f"  --removal {shlex.quote(label)} {shlex.quote(reason)} \\" for label, reason in args.removal),
        f"  --current-label {shlex.quote(args.current_label)} \\",
        f"  --date {args.date}", "```", "",
        "The timing script refuses to overwrite an existing log. Root go test ./... does not enter the benchmark module. "
        "CI checks both imported cases and generated validators. "
        "Pass --milestone LABEL REPORT for each saved case report to compare feature progress. "
        "Pass --history with the previous matrix to keep progress rows for stages without saved reports. "
        "Pass --removal LABEL REASON when a stage removes runnable cases on purpose. "
        "The JSON file next to the report records absolute timings, allocations, sample ranges and source hashes. "
        "Extend capture support, the importer, or local core fixtures when adding coverage. Add a fixed contract difference only after checking the public contract.",
        "", "## Source-function accounting", "",
        "Imported means replayed input cases from that function. It does not mean the complete function was ported. "
        "A zero means no runnable cases were transferred by the current extraction patterns.", "",
        "| Upstream test function | Var | Struct | Field | Rule | Blocked entries |", "|---|---:|---:|---:|---:|---:|",
    ]
    excluded_functions = Counter(r["function"] for r in inventory["records"] if blocked(r))
    for fn in inventory["test_functions"]:
        c = source_counts[fn]
        text.append(f"| {fn} | {c['var']} | {c['struct']} | {c['field']} | {c['rule']} | {excluded_functions[fn]} |")
    text += ["", f"Source inventory: {len(inventory['records'])} captured records. "
             "Excluded records are in benchmarks/validator/upstream/inventory.json after go generate. "
             "The source pin and license are in benchmarks/validator/testdata/upstream.", ""]
    output.write_text("\n".join(text))
    print(f"Wrote {len(rows)} rule rows and {len(core)} core rows to {output}")


if __name__ == "__main__":
    main()
