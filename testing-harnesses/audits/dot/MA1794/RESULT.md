# MA1794: follow-on bookkeeping changes after recycling unified-write buffers

Test-only A/B/C/D on top of the independently qualified MA1792 patch. Modes: current patched baseline, avoid copies of pending record slices when ownership has already transferred, retain an at-most-64-KiB private write buffer between idle batches, and both together. Three rotated repetitions in three unified lanes and a split control; all 4,992 signed whole reads after reopen match.

Avoiding record slice copies reduced allocations by 264–409 per 96 medium serial writes and by 5–19% allocated bytes in those paired runs. Its medium/parallel and small/parallel byte savings did not replicate across every pair, and its split control observed allocation jitter of similar scale. The small idle buffer retention provided no consistent allocation or CPU benefit. Keep the straightforward MA1792 patch only for now; this experiment is a portable code handoff if a stronger serial-heavy workload later justifies the additional changes.

Apply MA1792's generator or zero-fuzz patch to pinned disposable source, then apply this generator, gofmt, add this root test and run `go test -short -v -count=1 -run '^TestMA1794ReuseTxnPutBuffers$'` with **GOTMPDIR** on ext4. The generator expects the MA1792 change but no test flag.
