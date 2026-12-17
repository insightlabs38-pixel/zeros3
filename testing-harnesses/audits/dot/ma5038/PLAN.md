# MA5038: ready-first unlink sort with exact concatenation compatibility

One standalone pristine DF123/124 patch, not layered on the wide-swap
stamp. MA5026 found a setup-only saving from sorting the ready subset
and comparing normal tier/ID components without building strings.
Keep a concatenation fallback whenever tier names are prefix-related,
so even future names preserve the old order. Keep the mutex, FD
eviction, error prefix, syscall and directory sync path unchanged.

Native ordinary/race must see a real ext4 remove fail on a nonempty
synthetic directory after exactly one prior ordered unlink. Check
first-prefix bytes and counts, successful retry, an unswapped path
untouched, and generic prefix-related key comparisons. Retain existing
reader/FD controls and two crash-cut groups. Require two focused
retire-all controls, both Linux builds and exact independent inverse.
Do not infer whole-GC timing from MA5026's setup-only benchmark.
