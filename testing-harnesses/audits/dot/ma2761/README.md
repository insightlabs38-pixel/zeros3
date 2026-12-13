# MA2761: actual short-object all-live holdout

Independent MA2754 qualification against exact owner source. Freeze
1,536 ordinary 64-byte objects with real one-piece authority pins
in nine 16 KiB-target groups. Small-object segments are disabled
for the fixture so it deliberately exercises actual one-piece pins,
not segment-packed objects. Six alternating pairs each exercise
three online maintenance passes, with either all keys live or 308
retired after pruning.

- All-live: copied 394,800→0 frame bytes, 24→0 compactions.
  Allocation fell 17.5% in every pair, but there was no repeatable
  elapsed or CPU improvement. Final nine group files retained
  exactly 195,128 bytes in both treatments.
- Retire: copied 335,110→121,260 bytes and compacted 23→10 times.
  All 308 tombs dropped; final eight files used 159,835 bytes in
  both treatments. Allocation fell 9.4% in all six pairs. Five
  of six elapsed and CPU pairs favored the guard, but timing
  included a host outlier and is secondary to deterministic counts.
- All 33,168 retained whole-object reads, 900 signed HTTP range
  responses, absent retired keys, and deep verification after
  reopen matched. Scope is a 16 KiB target; MA2750/MA2754 separately
  validate the default 1 MiB target on native short-record fixtures.

Reproduce with Go 1.27 using `run.sh` and the owner tests; receipt
contains seed file identities, equal final inventories and raw pairs.
Neither timing nor allocation includes setup, pruning, or verification.
