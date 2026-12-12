# MA2123: right-size the staged seal writer's verification buffer

Pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Only bound buffer bytes by the actual stored body length, still
using at most 1 MiB. The writer re-reads and hashes the entire
staged segment and verifies the header, index and decoded source
blocks as before. The independent tested SHA fold is not included.

MA2120's byte-identical store clones measured 2,505,496→1,475,352 B
allocated for a 17,070-B seal; the 1,473,399-B case allocated about
the same. Timing was mixed. Exact physical segment and descriptor
bytes, signed lifecycle and independently sealed readback are preserved.

Qualified engine: `24af59cc5bbc25c40f0ac2063d36d59fc519aeb8`.

Six focused and four race groups, 54 signed lifecycle responses,
exact release envelopes/layouts, short staged-write and reopened
cursor, concurrent sealing, clean pinned application and both
Linux architectures passed.
