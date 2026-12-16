# MA4268 (conditional): retain only the verified suffix across adjacent output pulls

MA4254 measures the full-window carry's live memory explicitly.
A retained sub-slice of a large decoded array still pins the whole
array. For a split crossing a verified target window, clone just the
unserved suffix into the body, and let the next same-body adjacent
range job copy only from its proven coverage. Do not fabricate leading
bytes, insert an incomplete window into the general window cache,
or retain across wrong offset/target, error or closed context.

Factor four coherent cases on the same frozen signed fixture:
stock, whole-window carry, suffix-only, and suffix size/eligibility
bounded. Use a size/CPU control: cloning a nearly-whole window might
cost more than it saves, while a tiny verified suffix is interesting.
A cache cap per body is not a throughput claim. Recheck first-write
hold heap, 1/8/32 active requests, small non-regression and the
cache-disabled/verified-reused lanes. Record actual captured suffix
distribution before choosing a bound. Do not promote the original
full-window carry if the warmed concurrent retained heap is too high.

Recovery boundary: reuse the SHA-verified MA4254 stock/full executables
and frozen records where present. If a disposable artifact disappeared,
rebuild only its exact executable or reconstruct the frozen input and
check the record-hash receipt. A changed record is a different benchmark
population, not a replacement for completed MA4254 receipts.
