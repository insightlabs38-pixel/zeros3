# DF64 state

- Owner token: 7cff00b83ec41b733b58b4fa6bdc69ee
- Source: research/next ed7845db (DF63 close: DF63_COMPLETE); incumbent engine zeros3.go e1378436… (DF59 Q2 baseline dbfb305b…)
- Lease-until: 2026-12-10T02:18:05Z
- Status: active
- Checkpoint: candidate c2 (zeros3.go 53bf5495402d0b26…): spans and serving casRead loops borrow store descriptors, bounded serving handles, LRU relink skip; warm lanes neutral (raw/ab-warm*), 1 KiB casRead route -47% (raw/cost-map.txt); targeted tests + race PASS.
- Remaining: decide fd-cache lock-free hit (upper bound measured); README/IDEAS; fast + strict root-qualify; cumulative DF59→DF64 comparison; Q2 (root-qualify, authority, authority-race) on final engine; static; close.
