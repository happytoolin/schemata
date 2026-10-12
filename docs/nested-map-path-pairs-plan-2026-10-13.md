# Nested map path pairs

The accepted full matrix selects nested invalid complete diagnostics at 86.90 ns after mixed invalid map keys at 88.89 ns. The previous fixed-key pair trials improve invalid cases but slow valid cases by about 24%; both are reverted. The new nested profile assigns 12.80% cumulative CPU time to cached path matching. Profile timings are separate from benchmark evidence.

This trial adds a five-fragment cache matcher. The generator selects it only for two dynamic map keys with a final static field fragment. It compares fragments directly and preserves the current next-unused-slot contract. A cache miss uses the original generated concatenation. Other paths keep the existing helper. No map traversal or acceptance changes are proposed.

Check complete captured records and first-error order. Native fixtures cover both changed keys, escaped keys, invalid UTF-8, empty keys, caller prefixes, and issue limits. Helper tests and fuzzing compare both matchers with an independent concatenation oracle and check unchanged destination storage. Measure valid and invalid nested structs, cold and reused buffers, changing keys, other maps, slice paths, and core rule controls. Keep all higher medians and ranges.
