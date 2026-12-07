# MA373: Identify remaining delta descriptor costs

After MA370 removed a duplicate manifest inventory scan, a metadata-only delta still copies all immutable descriptor entries and rebuilds its target UUID list. On a native 32,768-entry archive, test aliasing immutable entries, then reuse the base's exact verified UUID list only when there are no descriptor edits. Confirm emitted descriptor bytes, exact stats, and every normal base payload proof. The one-edit and v1 lanes are untouched.

Alternate modes give 108.56 MB baseline, 105.67 MB entry alias only, and 103.05 MB with exact UUID list reuse. Elapsed medians are 104.24, 87.27 and 117.45 ms, with visible noise in controls. This is a measurable allocation decomposition, not a general speedup. Do not adopt the alias: the return value would share slice elements with the base and its callback contract would need a stricter ownership guarantee. LR201 separately tests the larger suspected cost: full intermediate canonical JSON serialization.

Use the ablation on MA370, copy the native test into the same migrated root suite, and run go test -v -run '^TestMA373DescriptorAlias$'.
