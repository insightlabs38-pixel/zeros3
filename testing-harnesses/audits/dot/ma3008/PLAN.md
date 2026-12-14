# MA3008 · Size shared catalog scratch rather than merely sharing it

After MA3000 the remaining warm allocation is mostly one
256 KiB buffer. Compare that with 64 KiB plus one byte,
the preexisting maximum required to prove a page. Page proof
bounds and portable descriptor byte limits remain exact;
a large legacy descriptor may now need more Read calls.
Benchmark warm legacy at ordinary and wider descriptor sizes,
plus shared and edited paged equivalents. Keep 256 KiB if a
repeatable long-legacy loss outweighs a fixed allocation win.
