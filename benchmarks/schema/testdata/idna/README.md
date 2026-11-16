# IDNA2008 cross-check files

These files check the IDNA2008 tables and format checks of Schemata. The Schemata checks do not need Python.

| File | Source | License |
|---|---|---|
| `idna-tables-properties-12.0.0.csv.gz` | <https://www.iana.org/assignments/idna-tables-12.0.0/idna-tables-properties.csv>, compressed with `gzip -9 -n`. SHA-256 before compression: `160b72e33a377a84253393c572dc338879f39b93beccbb9cb9baebbf4d6dd743`. | CC0 1.0, as for all IANA registries |
| `classes.txt` | `corpus.py`, from the tables of [Python idna](https://github.com/kjd/idna) 3.19 for Unicode 17.0.0 | BSD-3-Clause, as for Python idna |
| `corpus.json.gz` | `corpus.py`, from Python idna 3.19 | BSD-3-Clause, as for Python idna |
| `corpus.py` | Schemata | Apache-2.0, as for Schemata |

The IANA table is the newest table that IANA publishes. It is for Unicode 12.0.0. `TestDerivedPropertyIANA` in `cmd/idna-tables` compares it with the derived property that Schemata computes for Unicode 17.0.0. Each code point that is assigned in Unicode 12.0.0 has the same property in both. The other code points can have a different property.

`TestDerivedPropertyPython` compares `classes.txt` with the derived property. All code points agree.

`corpus.json.gz` holds about 20,700 strings, each with the result that the `hostname` and `idn-hostname` formats must give. `TestIDNACorpus` checks them. `corpus.py` describes how the results differ from plain Python idna.

To write `classes.txt` and `corpus.json.gz` again, install idna 3.19 and run `python3 corpus.py` in this directory. Python 3.11 has the Unicode 14.0.0 version of `unicodedata`, which idna uses for Bidi classes, combining classes, and NFC. The script skips strings with a valid code point that `unicodedata` does not know.
