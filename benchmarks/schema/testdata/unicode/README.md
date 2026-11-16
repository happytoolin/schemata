# Unicode 17.0.0 data files

`cmd/idna-tables` reads these files to write `internal/idna/tables.go` of the Schemata runtime. Each `.gz` file is an unmodified file of Unicode 17.0.0, compressed with `gzip -9 -n`. The license is in LICENSE, a copy of <https://www.unicode.org/license.txt>.

| File | Source | SHA-256 before compression |
|---|---|---|
| `UnicodeData.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/UnicodeData.txt> | `2e1efc1dcb59c575eedf5ccae60f95229f706ee6d031835247d843c11d96470c` |
| `DerivedNormalizationProps.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/DerivedNormalizationProps.txt> | `71fd6a206a2c0cdd41feb6b7f656aa31091db45e9cedc926985d718397f9e488` |
| `DerivedCoreProperties.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/DerivedCoreProperties.txt> | `24c7fed1195c482faaefd5c1e7eb821c5ee1fb6de07ecdbaa64b56a99da22c08` |
| `PropList.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/PropList.txt> | `130dcddcaadaf071008bdfce1e7743e04fdfbc910886f017d9f9ac931d8c64dd` |
| `Scripts.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/Scripts.txt> | `9f5e50d3abaee7d6ce09480f325c706f485ae3240912527e651954d2d6b035bf` |
| `DerivedJoiningType.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/extracted/DerivedJoiningType.txt> | `f39ebe974825d6736aee15582250307aa532b2cfab3caf3f86bd23fddc9c5c4d` |
| `HangulSyllableType.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/HangulSyllableType.txt> | `5a57450afde0d082bc5026f7458649eac3b615490cc7e3d916b0367f1593c0e3` |
| `Blocks.txt.gz` | <https://www.unicode.org/Public/17.0.0/ucd/Blocks.txt> | `c0edefaf1a19771e830a82735472716af6bf3c3975f6c2a23ffbe2580fbbcb15` |
| `IdnaMappingTable.txt.gz` | <https://www.unicode.org/Public/17.0.0/idna/IdnaMappingTable.txt> | `87f05505dc026fdb2bff16132bdc68a8014675836882a9a2b1844540ad3be382` |

To update the Unicode version, replace every file with the same file of the new version, change `unicodeVersion` in `cmd/idna-tables`, and run `go generate ./...` in `benchmarks/schema`.
