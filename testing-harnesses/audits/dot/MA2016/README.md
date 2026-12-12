# MA2016: large explicit recall selection and dry-run allocation
DF80/DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Current dry recall builds a pack worklist only to discard it. It also
linearly scans the requested ID list for every remote pack. Prototype
counts only when dry, and tests a hash set beyond 32 inputs and packs.

- 36 truly offloaded signed local packs: dry-run counts and bytes
  matched stock for seven filter forms (empty, one, short, 32, all
  explicit, duplicates with missing IDs, missing only). Zero transfer
  for dry. Two actually selected packs recalled; the store reopened
  and replayed all 36 objects byte-for-byte.
- Dry allocations: all 7→0; two-ID 2→0; wide sparse 2→3 (map cost).
- Selection-only, 1,024 pack IDs × 64 requested: 181→12.7 µs median.
  8,192 × 256: 5.96 ms→94 µs. 65,536 × 16,384: 3.80 s→14.4 ms.
  These are hash membership scans, not restore elapsed or cold storage.
  One- and 16-ID microcases were slower, so don't route them through
  this prototype helper. MA2019 keeps the short slice condition inline.

This is test evidence and experiment code, not the qualified patch.
Run generator on a temporary copy of the pinned engine, copy test,
then `go test -short -v -run '^TestMA2016(DryRecallSelectionExact|SelectionWork)$' -count=1`.
