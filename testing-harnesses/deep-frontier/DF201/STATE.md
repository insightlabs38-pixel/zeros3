# DF201 state

- Status: DF201 IN PROGRESS. Contributor slot 2 of group DF200-DF203; DF203 integrates, qualifies and publishes.
- Owner token: df201-6edba7fbab26. Lease until 2026-12-26T07:23:53Z.
- Baseline pin: research/next 6bd62120a22fe0c636871e68e6c891da6e4f0436 (DF196_COMPLETE DF197_COMPLETE DF198_COMPLETE DF199_COMPLETE
  DF196_DF197_DF198_DF199_INTEGRATED, all leases released), engine blob 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e.
- Predecessor slot DF197: READY 21404851, released, integrated in the pin. No recovery needed.
- **Scope: a store's metadata repaired in place, exactly, also without domains** (sections 16j2, 16k). Map on the pin (raw/map_pin.txt): with sets beside the store,
  one bad sector in FORMAT.json, the journal, txn.key, a snapshot, volume or tree root, loose chunk or open segment has no supported way back, and most of them stop the store
  from opening. With domains the only way back is the whole older store in a new directory, without the commits since. Lost roots are not noticed at all.
- Baseline: the pin, `protect repair` and `protect restore`; a copy of the metadata files.
- Invariant: a file that proves itself is never touched; a candidate is live bytes with only the failing pieces replaced, and is written only after it proves itself (frames, digests, names) as a whole.
- Compared, not taken first: recovery data inside archives (a second scope if time permits); one root out of a lost store's domains; coded sets over small mutable files (a copy costs about 2% of packs).
- Seam: no remote transport (DF200), no platform code (DF202), no workflow front end (DF203). PROTECT.json version 3.
