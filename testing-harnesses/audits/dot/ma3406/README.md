# MA3406: actual production-floor follow-up debt after a busy build

Both arms include the separately qualified multipart notification.
At the real 16 MiB floor, place the first native checkpoint at a
controlled pause, drive another valid multipart journal burst, and
stop traffic before releasing it. Compare whether the candidate adds
a single post-success generation and how much replay is left.
Preserve the exact retained part and restart/deep-verify behavior.
A busy recheck still costs a generation and isn't a default from this
test; steady foreground latency and failure/close behavior still
need controls. This is not the unmodified stock comparison (MA3400).

## Result
Both arms used the qualified multipart trigger and the 16 MiB
floor. After 18,574 valid create/abort pairs, ordinary control
left 17,249,830 B uncovered; the post-success recheck ran one
additional generation and left zero. Race: 17,297,434 B vs
zero. Both matched retained part, reopened namespace and deep
verification. The second generation is real work: this establishes
a quiet-case scheduling gap, not better steady-state throughput.
MA3411 separately qualifies the standalone runtime change.
