# MA523 measured: validating one buffered frame shows a stronger effect

The same two rigorously pinned native frame sequences from MA517; 9,216 clean sweeps in eight mirrored processes, CRC and sequence validated to the same end, exact callbacks and physical bytes/read calls unchanged. No-writer, callback, grouped journal or issue-reporting behavior is replaced. Each whole-frame view must have passed the existing checks before fast acceptance; otherwise the original scanner runs.

| Physical validation | Contiguous candidate CPU | Copy-only MA517 in matching assembly | Same-binary alias |
|---|---:|---:|---:|
| Compact | −12.7%, −33.5% | +4.2%, −19.4% | +8.4%, +53.3% |
| JSON | −36.1%, −24.6% | −22.0%, −12.7% | −17.8%, −5.3% |

These are stateless synthetic repetitions of real input frames, not end-to-end store verification. Alias variation is substantial and the in-memory JSON candidate even runs slower in one pair. Applying allocations and I/O stay flat. Preserve the patch; qualify actual clean-store Verify plus a sealed-history case in MA528 before selection.
