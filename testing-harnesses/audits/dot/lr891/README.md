# LR891: Signed multipart lifecycle model and a concurrent cut

[Jaber et al., OSDI 2026](https://www.usenix.org/system/files/osdi26-jaber.pdf)
and [Fernando et al.](https://www.amazon.science/publications/validating-a-high-performance-cloud-object-store-with-lightweight-formal-methods)
motivate deriving expected external state from a small independent
model rather than letting stock behavior act as the only oracle.

Three seeded 120-transition walks per mode passed in normal and
race: 1,440 checked state transitions total. The model tracks session
and committed object state independently and compares signed visible
uploads and parts, exact checked multipart roots, signed GET bytes,
and clean reopen. Every seed exercised create, first part, replace,
abort, complete and reopen. Both the compact baseline and detached
trial matched, not merely each other.

A separate test pauses the already captured mark after the first
observer and performs real signed replace, abort, first part,
completion and creation. Both lanes saw exactly three old part
roots, then two current part roots and three publicly visible
sessions (including the empty one). All old/new digests and the
completed body matched. This proves a controlled capture cut and
clean replay, not arbitrary crash atomicity or writer throughput.
No engine default changed.
