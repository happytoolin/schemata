# Map key count trial

The PR #11 full matrix ranks invalid complete Keys diagnostics first at 135.1 ns. The sealed PR #11 native binary is the before binary. The [profile evidence](map-key-count-profile-evidence-2026-10-12.json) ties it to earlier paired samples.

The [profile](map-key-count-profile-before-2026-10-12.txt) records map iterator Next at 24.62% cumulative, Init at 11.87%, and the key-only iterator at 14.29%. Cumulative costs overlap. System calls account for part of the profile. This selects a trial and does not establish a timing gain.

The generator will size its key slice to len(map), write each key by index, and stop after that count. Keep the eight-key stack buffer and allocate only for larger maps. Sorting, issue order, Check code, and value loads remain unchanged. Maps must remain unchanged during validation. Edit the generator, then generate all modules.

Run all module tests, race checks, vet, importer checks, and generated source checks. Run mode, map, and time fuzzing before timing. Compare all 1,685 case records. Measure the target first with five alternating serial two-second samples. If it improves, check map sizes through 1,024 and 4 KiB value-copy controls. Repeat any clear regression. Keep all samples and refresh the full matrix only for an accepted change.

The initial candidate b329e76 has a slower empty-map median. Its full controls and repeats remain in [the initial report](map-key-count-initial-trial-2026-10-12.md). The revised candidate skips the collector when the count is zero. The reference slice is nil in that internal branch and is used only for iteration. All validation results remain unchanged.
