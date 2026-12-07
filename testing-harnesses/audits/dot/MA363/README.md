# MA363: Keep concurrent chunk-cache feedback receipts coherent

The adaptive chunk-cache controller reads counters before its window-close CAS. One caller can sample a newer expected receipt but install an older lookup total. The three baseline counters can also end up describing different windows. This is a feedback-control issue, not a stored-data or cache-integrity fault.

A 35-ordering model shows 10 lookup-receipt rewinds and nine split final receipts in the current algorithm. Rejecting backward lookup totals removes the rewinds but still leaves six split receipts. Serializing only the rare feedback path, or committing one complete receipt in the model, removes both. These counts describe possible schedules, not their production frequency.

The prototype serializes feedback closure without locking ordinary cache reads. It samples matching hit/lookup totals, rechecks thresholds after acquiring the guard, publishes the receipt, and releases ownership. Focused race tests passed for sequential thresholds, concurrent receipt monotonicity and a busy-owner handoff. No default selection or workload-throughput claim; recheck admission rate and eviction/revalidation behavior under skewed signed reads before integrating.

Patch base: MA356 raw 1f8ddd905ff332a281cd3b6067759afdbe93d1e145364b7291577207cdd00daa; result 847f0b57cf26052bcc05a38e579943e4f9a5b4d3f13f024181ae70c468525261. Run python3 code/interleavings.py, and go test -race -run '^TestMA363' zeros3.go ma363_feedback_test.go after copying in the test file.
