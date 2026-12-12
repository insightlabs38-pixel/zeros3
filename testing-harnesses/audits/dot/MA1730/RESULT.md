# MA1730 | Reuse parsed records only inside exclusive reconstruction planning

Independent patch for DF77/78 at 6f3505b4ce112793e6ea6245bd2485b0f8933416. Apply with patch --fuzz=0 -p1. The exclusive offline repack entry may reuse the already parsed authority records within a planner family. Online/direct maintenance and served reads do not use hints. The dedicated hint field does not widen the existing overlay or disable reload after an incompatible body read.

The B5 and real release plans matched field-for-field and reproduced object bytes. The existing B5 repack/reopen and repeated-span serving checks passed. Four focused tests, three race tests, Linux amd64/arm64 builds and exact zero-fuzz output. On this Go amd64 build the reader structure rose from 440 to 448 bytes but allocated 448 bytes before and after, and existing field offsets are retained. The normal reader does not run a map lookup for a nil hint.

[MA1729](../MA1729/) measured about 9–13% fewer allocated bytes for the complete offline plan with these hints. This is not a serving, complete repack, or stored-size gain. Independent of MA1714 budget admission and MA1718 pricing reuse.
