# MA3206 · Fuzz the combined anchored-key comparator at prefix limits

The ordinary compact index fuzzer covers small stock-slice keys.
Build two qualifying 4,096-key packed sets once, with common byte
prefixes crossing 255 and mixed Unicode suffixes across anchor blocks.
Fuzz exact binary-search rank and hit/miss against Go's ordinary
sorted strings. Also run the owner snapshot-index fuzz target on the
same stamped MA3203 implementation. Inputs are local anonymous
strings only; no file, network or production-layout mutation.
