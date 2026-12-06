# LR144 reproduction

Build code/sort.go with Go 1.27.0, standard library only. Run the binary
twice, using the pinned MA216 source and its standalone ELF as sole
positional arguments. Both must be readable and over 100 bytes. Use
GOMAXPROCS=2 and pin to two logical CPUs. Clone input before timed
regions so that all sorts see exactly the same order. Measure elapsed
and cumulative heap (stack not included) and retain verification
digests. Critical comparisons are ratios paired within each of five
rotating mode orders per shape, not benchmark process averages. Inputs
and experiment binary hashes in raw scope. Sort-only test uses valid
inventories (equal keys have equal length). Native failure behavior
work remains for MA221.
