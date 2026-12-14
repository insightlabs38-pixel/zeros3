# MA3064 · Qualified exact dictionary index simplification

[Standalone patch](sealed-df94-dictionary-index-simplification.patch)
against DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`.
Discard a gram once the occurrence cap already excludes it from
dictionary candidates. Allocate the 2 MiB filter only if a literal
contains a viable six-byte gram. Selection order, scoring and
envelope bytes are unchanged in the tested cases.

Six focused and six race groups passed, including exact stock gram
profiles, native dictionary and residual lifecycle, and corruption
rejection. Both Linux builds and exact reapply passed. Producer
identities O and P were refreshed. [MA3059](../ma3059/README.md)
measured about 2 MiB less per gram-free encode and 47% lower CPU on
its repeated-data shape. This is not a general optimize speed claim.
