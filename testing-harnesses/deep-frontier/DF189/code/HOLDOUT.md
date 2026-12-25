# DF189 held-out set (written before any of it was fetched)

Engine frozen: zeros3.go dfe6531628c2b47dfeef7b2b7be4df3c6ef7dff4, 2026-12-25T13:24:15Z. Pin: zeros3.go 3ffafc0f. Not used for any decision before.

1. `linux`: Linux 6.9, 6.10, 6.11 (release tarballs), each file an object, changed files put again, one snapshot after each release.
2. `rust`: rust-lang/rust 1.80.0, 1.81.0, 1.82.0, the same way (sources without submodules).
3. `pin's scale`: 1M synthetic objects of 256 B, repeated from the cost map (not held out: named so in the tables).

Runs: code/lab.sh, 5 rounds of `steps`, 3 of `offline`, order changing by round, the pin twice; `digest` once. Medians, new / pin.

Expectations
1. `digest` equal in every input: live chunks with lengths, manifests, counters, issues, and what an observer hears, in order.
2. First mark after an open (rebuild): CPU at most 0.85, peak resident memory at most 0.75.
3. `verify`: CPU at most 0.90, peak at most 0.80. `gc`, `stats`, `usage`: CPU at most 1.03, peak at most 0.85.
4. Second mark: CPU at most 0.5. Idle and change marks: at most 1.05 or within the pin's own spread.
5. The graph's memory at most 0.85.
6. Open: unchanged (at most 1.03 or within the spread).
