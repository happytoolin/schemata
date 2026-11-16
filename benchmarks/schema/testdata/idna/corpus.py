"""Writes the IDNA cross-check files in this directory from the Python idna
package (https://github.com/kjd/idna), a strict IDNA2008 implementation.

Usage: python3 corpus.py, with idna 3.19 installed.

classes.txt holds the PVALID, CONTEXTJ, and CONTEXTO ranges of idna. The test
of cmd/idna-tables compares them with the derived property that Schemata
computes.

corpus.json.gz holds strings, each with the result that Schemata must give for
the hostname and idn-hostname formats. The results come from idna, with
these additions, which follow docs/json-schema.md:

- hostname is RFC 1123: ASCII letters, digits, and hyphens. A label that
  starts with "xn--" must pass idna.ulabel. Other labels can have "--" in
  the third and fourth positions.
- idn-hostname is idna.encode with the UTS 46 mapping and STD3 rules.
- Neither format allows a final dot.
- Both apply the Bidi rule of RFC 5893 to each label of a name with an RTL
  label. idna applies it only to the RTL labels.

idna reads Bidi classes, combining classes, and NFC from the Python
unicodedata module, which can have an older Unicode version than idna. The
corpus has no string that idna maps or decodes to a code point that
unicodedata does not know.
"""

import gzip
import json
import os
import random
import re
import unicodedata

import idna
import idna.core
import idna.idnadata
import idna.intranges

assert idna.__version__ == "3.19", idna.__version__
assert idna.idnadata.__version__ == "17.0.0", idna.idnadata.__version__

HERE = os.path.dirname(os.path.abspath(__file__))
rng = random.Random(5891)


class Unknown(Exception):
    """idna cannot give a result with the unicodedata of this Python."""


def known(s):
    """Raises Unknown when s has a valid code point that unicodedata does not
    know. An invalid code point fails in either Unicode version."""
    classes = idna.idnadata.codepoint_classes
    for c in s:
        if unicodedata.category(c) == "Cn" and any(idna.intranges.intranges_contain(ord(c), r) for r in classes.values()):
            raise Unknown(s)


def rtl(label):
    return any(unicodedata.bidirectional(c) in ("R", "AL", "AN") for c in label)


def bidi_domain(labels):
    """Applies the Bidi rule to every label of a name with an RTL label."""
    if not any(rtl(label) for label in labels):
        return True
    for label in labels:
        try:
            idna.core.check_bidi(label, check_ltr=True)
        except idna.IDNABidiError:
            return False
    return True


LDH = re.compile(r"[A-Za-z0-9-]+")


def hostname(s):
    if not s.isascii() or len(s) > 253:
        return False
    decoded = []
    for label in s.split("."):
        if not 1 <= len(label) <= 63 or not LDH.fullmatch(label) or label[0] == "-" or label[-1] == "-":
            return False
        if label[2:4] == "--" and label[:2].lower() == "xn":
            try:
                u = idna.ulabel(label)
            except idna.IDNAError:
                return False
            known(u)
            decoded.append(u)
        else:
            decoded.append(label.lower())
    return bidi_domain(decoded)


def idn_hostname(s):
    try:
        mapped = idna.core.uts46_remap(s, std3_rules=True)
    except idna.IDNAError:
        return False
    known(mapped)
    try:
        idna.encode(s, uts46=True, std3_rules=True)
    except idna.IDNABidiError as e:
        if e.code == "bidi_unknown_direction":
            raise Unknown(s)
        return False
    except idna.IDNAError:
        return False
    labels = mapped.split(".")
    if labels[-1] == "":
        return False
    decoded = []
    for label in labels:
        u = idna.ulabel(label)
        known(u)
        decoded.append(u)
    return bidi_domain(decoded)


def suite_strings():
    out = []
    folder = os.path.join(HERE, "..", "..", "..", "..", "jsonschema", "testdata", "json-schema-suite", "optional", "format")
    for name in ("hostname.json", "idn-hostname.json", "idn-email.json"):
        with open(os.path.join(folder, name), encoding="utf-8") as f:
            for group in json.load(f):
                for test in group["tests"]:
                    if isinstance(test["data"], str):
                        s = test["data"]
                        if name == "idn-email.json":
                            s = s.rpartition("@")[2]
                        out.append(s)
    return out


# Code points with distinct roles in the rules: letters of each Bidi class
# and joining type, the CONTEXTJ and CONTEXTO code points, marks, mapped and
# ignored code points, and label separators.
ALPHABET = [
    "a", "l", "z", "A", "0", "9", "-", "_", ".", "。", "．", "｡",
    "·", "α", "β", "͵", "Δ",
    "א", "ב", "׳", "״", "\u05b0",
    "ء", "ا", "ب", "ي", "\u064b", "٠", "١", "۰", "۱", "۽",
    "क", "\u094d", "ष", "\u0903", "\u0300", "\u0301", "\u0323", "\u0488",
    "\u200c", "\u200d", "\u200b", "\u00ad", "・", "ぁ", "ァ", "丈",
    "ß", "ς", "é", "e", "Ａ", "１", "⒈", "ـ", "ߺ",
    "\u1100", "\u1161", "\u11a8", "가", "་", "〇", "\u302e",
]


def alphabet_strings():
    out = list(ALPHABET)
    for x in ALPHABET:
        for y in ALPHABET:
            out.append(x + y)
    for _ in range(4000):
        n = rng.randint(3, 8)
        out.append("".join(rng.choice(ALPHABET) for _ in range(n)))
    return out


def sample_code_points():
    """Two code points of each block of 128 that unicodedata knows, alone and
    between Latin letters."""
    out = []
    for block in range(0, 0x32000, 128):
        # A JSON string has no surrogate code point.
        cps = [cp for cp in range(block, block + 128) if unicodedata.category(chr(cp)) not in ("Cn", "Cs")]
        for cp in rng.sample(cps, min(2, len(cps))):
            c = chr(cp)
            out += [c, "a" + c]
    return out


def nfc_strings():
    out = []
    marks = ["\u0301", "\u0323", "\u031b", "\u0302", "\u0308", "\u0345"]
    for base in ["a", "e", "o", "u", "á", "ạ", "ơ", "ω", "ὠ"]:
        for m1 in marks:
            out.append(base + m1)
            for m2 in marks:
                out.append(base + m1 + m2)
    for l in range(0x1100, 0x1113, 6):
        for v in range(0x1161, 0x1176, 5):
            out.append(chr(l) + chr(v))
            for t in range(0x11a8, 0x11c3, 9):
                out.append(chr(l) + chr(v) + chr(t))
                out.append(chr(0xAC00 + ((l - 0x1100) * 21 + (v - 0x1161)) * 28) + chr(t))
    return out


def length_strings():
    out = []
    for n in (62, 63, 64):
        out.append("a" * n)
        out.append("a" * n + ".com")
    for c in ("ü", "丈", "א", "\U0001d7ce"):
        for n in range(15, 60, 3):
            out.append(c * n)
    for n in (249, 250, 251, 252, 253, 254):
        s = ".".join(["a" * 61] * 4)
        out.append((s + ".abcdefghijk")[:n].rstrip("."))
    return out


def a_labels(strings):
    """The A-labels of the valid U-labels in strings, and changed copies."""
    valid = set()
    for s in strings:
        try:
            a = idna.encode(s, uts46=True, std3_rules=True).decode("ascii")
        except idna.IDNAError:
            continue
        valid.update(label for label in a.split(".") if label.startswith("xn--"))
    out = []
    for label in rng.sample(sorted(valid), min(1500, len(valid))):
        body = label[4:]
        i = rng.randrange(len(body))
        c = rng.choice("abcdefghijklmnopqrstuvwxyz0123456789-")
        out += [label, label.upper(), "xn--" + body[:i] + c + body[i + 1 :], "xn---" + body]
    return out


def main():
    base = suite_strings() + alphabet_strings() + sample_code_points() + nfc_strings() + length_strings()
    labels = a_labels(base)
    pool = labels + base[:2000]
    domains = [".".join(rng.choice(pool) for _ in range(rng.randint(2, 3))) for _ in range(1000)]
    seen = set()
    cases = []
    skipped = 0
    for s in base + labels + domains:
        if s in seen:
            continue
        seen.add(s)
        try:
            cases.append([s, hostname(s), idn_hostname(s)])
        except Unknown:
            skipped += 1
    data = {
        "idna": idna.__version__,
        "idnaUnicode": idna.idnadata.__version__,
        "unicodedata": unicodedata.unidata_version,
        "cases": cases,
    }
    text = json.dumps(data, ensure_ascii=True, separators=(",", ":"), sort_keys=True)
    text = text.replace('],["', '],\n["')
    with gzip.GzipFile(os.path.join(HERE, "corpus.json.gz"), "wb", mtime=0) as f:
        f.write(text.encode("ascii") + b"\n")
    with open(os.path.join(HERE, "classes.txt"), "w", encoding="ascii") as f:
        f.write(f"# PVALID, CONTEXTJ, and CONTEXTO ranges of Python idna {idna.__version__}, Unicode {idna.idnadata.__version__}.\n")
        f.write("# Written by corpus.py. Every other code point is DISALLOWED or UNASSIGNED.\n")
        rows = []
        for name, ranges in idna.idnadata.codepoint_classes.items():
            for r in ranges:
                lo, hi = r >> 32, (r & 0xFFFFFFFF) - 1
                rows.append((lo, hi, name))
        for lo, hi, name in sorted(rows):
            f.write(f"{lo:04X}..{hi:04X};{name}\n")
    valid = sum(1 for c in cases if c[2])
    print(f"{len(cases)} cases, {valid} valid idn-hostname, {sum(1 for c in cases if c[1])} valid hostname, {skipped} skipped")


main()
