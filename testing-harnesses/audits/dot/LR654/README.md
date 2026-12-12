# LR654: private maintenance handle suppresses only its own read-ahead
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Repeats
the bounded hot-copy experiment using an owned packed handle and a
scoped read context, not a process-wide switch. It still uses the normal
page cache and all record/whole-copy proof checks. Never sets this flag
on a borrowed serving file descriptor.

| Family | Normal copy + placement | Scoped copy + placement |
| --- | ---: | ---: |
| curl | 8.966 MB GET+PUT | 6.574 MB GET+PUT |
| zstd | 7.778 MB GET+PUT | 5.602 MB GET+PUT |

All 12 current signed replays exact and local after placement; four
protected backups restored byte-exactly. Existing sequential serving
control with ahead on used 7 instead of 61 GETs for identical bytes;
random-read control passed (no speculative windows). This is ordinary
pack maintenance only, not a new promotion operator or a global
serving policy. Active lifecycle code remains experimental.

Copy both tests (this and LR642 helper), set LR631 corpus and ext4
workspace. Apply the provided test-only engine diff at zero fuzz.
`go test -short -v -run '^TestLR654CurrentRepeatHistoricalPromotionLifecycle$'`
and `go test -short -v -run '^TestDF80Readahead$/^(sequential|random)$'`.
