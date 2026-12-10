# DF64 state

- Owner token: 7cff00b83ec41b733b58b4fa6bdc69ee
- Source: research/next ed7845db (DF63 close: DF63_COMPLETE); incumbent engine zeros3.go e1378436… (DF59 Q2 baseline dbfb305b…)
- Lease: released
- Status: closed, DF64_COMPLETE
- Result: final engine zeros3.go sha256 72712a95…: uncached block spans and serving per-record reads (sync chunk, bulk fetch, multipart reassembly) borrow store descriptors; serving handles bounded to 8; LRU relink skip. Warm reads verified near the SHA/inflate floor; cumulative DF59→DF64 equal within A/A. No format change. Q2 (DF60–DF64): fast, strict root-qualify, authority, authority-race (3 pre-existing acks, raw/ack-authority-race.tsv), static PASS.
- Next: IDEAS.md handoffs (D64-L lock-free fd-cache hit, D64-C codec, D64-W reconstruction windows); open pre-existing flakes B4/FB03/Q60-1.
