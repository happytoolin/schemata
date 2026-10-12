# Small map iterator stop trial

PR #9 is ready at `5e94221`, with all final-head CI checks passing. Its full matrix puts invalid complete nested map diagnostics first at 140.8 ns. Keys is 138.9 ns. All 371 input groups match the preceding matrix.

A separate four-second [profile](small-map-iterator-stop-profile-before-2026-10-12.txt) uses the sealed paired after binary. Iterator Next accounts for 25.72% flat and 29.09% cumulative samples. Iterator initialization accounts for 10.58% cumulative samples. String concatenation accounts for 14.18% cumulative samples. Cumulative values overlap and must not be added. System calls are also present. The profile selects work; it does not establish a timing gain. See the [source and binary evidence](small-map-iterator-stop-profile-evidence-2026-10-12.json).

The current one-entry loop calls the iterator again after yielding its only entry. The two-entry and three-entry collection loops also continue once after reaching their known count. The trial will return after the single yield and break after filling each small entry buffer. The API requires the map to remain unchanged. The larger-map collection loop and boolean path will retain their current behavior.

Keep the same full case records, mode parity, sorted first issue, limits, size boundaries, key forms, 32-byte values, and 4 KB fallback controls. Run correctness and fuzz checks before timing. Measure the two slowest complete inputs first, then the controls. Publish the full matrix only if the change has a measured gain. Commit and push the completed evidence and changes.
