# Direct two-entry map yields

Start at PR #17, commit c71e2e8. The matrix still selects mixed TestKeys diagnostics at 106.1 ns, with a wide range. A separate four-second profile attributes 26.70% cumulative samples to map iterator Next and 10.54% to iterator Init. Concatenation remains 10.30%. The profile selects the workload; it is not timing evidence.

For two ordered map entries, retain the first key and value. Compare the second key and yield both entries directly in ascending order. Avoid the temporary entry array, indexed stores, whole-entry swap, and second range loop. Keep one map iteration. Preserve early consumer stop. Other map sizes and bool traversal retain their source. Generated methods retain their source.

Use existing ordering, early-stop, named-key, pointer-value, and fuzz tests. Add a two-entry large-value fixture to check complete value copies. Run generation, tests, race tests, vet, importer checks, and fuzzing in all four modules. Keep all captured records identical. Seal a PR #17 binary with the same current test harness. Measure mixed TestKeys valid and invalid cases and size-two value-copy cases first. Keep costs and wider ranges. Retain the change only with measured gains.
