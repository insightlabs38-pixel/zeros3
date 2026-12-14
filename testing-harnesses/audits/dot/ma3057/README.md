# MA3057 · Qualified reuse of the same dictionary-seeded writer

[Standalone patch](sealed-df94-same-dictionary-writer-reuse.patch)
against DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`.
A frame reuses the writer only when it tries a second program against
the same dictionary. Single-program frames still use their old path;
each output has its own buffer. No dictionary selection or format
change. Producer identities O and P were regenerated for the code
change, so derived cached planner results may be repopulated.

13 focused and 13 race groups passed, including 25 exact seeded
streams and native dictionary and residual lifecycle checks. Both
Linux builds and exact reapply passed. [MA3052](../ma3052/README.md)
measured 6–16% less allocation across two-program test shapes, with
mixed CPU; this is not an optimizer-wide speed claim.
