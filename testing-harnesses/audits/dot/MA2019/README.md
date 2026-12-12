# MA2019: fixed-cost short recall and zero-worklist dry run
Base `4074ce8cc838b1dfee37962979978d1adcefa1ea`; engine
`35aa81b3156f777d4d929b35fd3ea93998caff60`. Apply only to this base
with the included script; patched engine `9935550951250a440cbd5c8fde632e9bdb8ebbdc`.

- Empty and short filters keep the existing inline membership test.
  Larger lists (both >32 packs and >32 IDs) build one set, preserving
  selected pack order and duplicate-ID behavior.
- Dry run never constructs the pack worklist: actual 36-pack warm
  repeat 7→0 allocations for all; 2→0 for two IDs. Wide sparse
  2→3 (the set). MA2016 measured big membership scans independently;
  transfer-dominated recall won't see those multipliers.
- Seven real dry-run filter forms match stock without GET/PUT. The
  wide selection recalled two real packs; fresh reopen replayed all.
  Same staging order, worker cap, errors and verified
  publication. No on-disk format or O/P producer digest change.
- Five focused tests, four under race, Linux amd64/arm64 builds;
  source identity regenerated and the patch reapplied at zero fuzz.

Independent of MA2012; applying both requires regenerated source
identity even though implementation hunks are disjoint.
