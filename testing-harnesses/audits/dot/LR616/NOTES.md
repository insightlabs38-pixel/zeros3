# LR616: Logical zero spans are not filesystem layout metadata

[SHELF/Spice (OSDI ’26)](https://www.usenix.org/system/files/osdi26-holmes.pdf)
§2 and Table 1 describe snapshot workloads with both sparse overlays and
workload-dependent zero-page counts. This motivates testing repeated
bytes as a workload shape, not assuming every snapshot is sparse.
[DINGO (OSDI ’26)](https://www.usenix.org/conference/osdi26/presentation/athlur)
separates logical maintenance declarations from physical I/O scheduling.
Those systems change how to fetch or map bytes; this sketch experiment
does not. [Linux lseek(2)](https://man7.org/linux/man-pages/man2/lseek.2.html)
documents that a filesystem may conservatively report written-zero or
unallocated ranges as data. Even a correct physical hole map is not
the CAS byte authentication proof.

The selected algorithm reads the whole logical span and retains the
existing SHA-256 proof. Once a complete byte count proves that an input
block is zero, its internal windows are duplicates of the first such
window already visited. Test dense written zeros and actual sparse
holes with identical logical bytes. Measure filesystem allocation
and stage/reader CPU independently, not as a disk-throughput claim.
