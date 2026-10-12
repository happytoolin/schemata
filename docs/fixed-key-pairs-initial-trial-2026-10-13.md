# Fixed-key pair initial trial

Commit `da1e037` combined singleton and two-entry dispatch. The two-second alternating paired run has five samples per binary and case. Invalid mixed map diagnostics changes from 93.40 ns (92.81–93.89) to 87.29 ns (85.58–89.76), a 1.070× ratio with separate ranges. Valid diagnostics changes from 14.86 ns (14.53–14.90) to 18.32 ns (18.14–19.16). That separate valid-case cost prevents acceptance. Reported bytes remain eight for invalid input and zero for valid input. Rounded allocation counts do not mean all invalid calls avoid allocation.

The next trial restores the original singleton dispatch before the new two-entry branch. It must be measured again. Compiler diagnostics still mark both entry closures as inline candidates. The valid-case cost has no established compiler cause.

See [samples](bench-fixed-key-pairs-focus-2026-10-13.txt), [medians](bench-fixed-key-pairs-focus-2026-10-13.json), and [environment](bench-fixed-key-pairs-focus-2026-10-13.environment.json). The canonical matrix remains the completed displaced-path result.
