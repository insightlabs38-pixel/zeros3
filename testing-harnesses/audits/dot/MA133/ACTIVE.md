# MA133 active: known absence at the end of a cache file
Base through MA132 SHA-256 8459bc02528baaf685b3d30ad24b2ff6a925c27ad7f03beabe55cfa3cb69dd12 on closed DF44 f59a37a6a703ecfe893fb522540d822336de658b.

Test an observed extent hint for misses beyond the cache file; an unknown extent must do the old read, and any in-range slot still goes through the existing magic, position-bound CRC, and application proof. Grow the hint only after a successful local slot write. Compare the independent extent-stat lane against fusing prior allocated-byte accounting and extent from the same handle stat. No broader inference about sparse in-range holes, no disk format change, and no permission to change actual remote data.

Verification covers extension, short tail, holes, reopening and retirement; benchmark existing hits, out-of-file misses, in-range misses and writes independently. Run actual native cold/restart replay and record eligible miss frequency before drawing performance conclusions.
