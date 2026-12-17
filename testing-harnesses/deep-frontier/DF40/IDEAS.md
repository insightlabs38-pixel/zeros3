# DF40 ideas and handoffs (measured where stated; none authorized beyond DF40)

1. **Structural seal codec: Previous back-reference.**
   - Every V2 PUT that overwrites carries `Previous`, the archived prior root. It always equals the key's current
     root except for the fresh archive version UUID and the archive time (`raw/b1-screen.jsonl`: 2016/2016 on npmA,
     450/450 on jsonA).
   - Encoding that as a back-reference inside sealed blocks measured:
     - npmA: 618 KB → 486 KB sealed (−21%);
     - raw compact frames 220 → 185 B per mutation.
   - Cost: a decoder needs per-key state, so blocks stop being independent. Use it only within a block or a
     segment, with the key's prior root in the same segment, or a plain frame otherwise. Not built.
2. **Manifest v3 for single-chunk objects.**
   - About 97% of npmA versions are one chunk. There, the chunk SHA-256 equals the object SHA-256, and the
     chunk-list ID is derivable. That is about 64 of 337 B per version.
   - A new manifest version could elide both; it is a format fence like `manifestbin`.
3. **Manifest/journal duplication.** The journal PUT and the manifest both carry the UUID, size, ETag, content
   type and version. The journal binds the manifest by SHA-256, so neither can drop them without changing what
   each proves alone. This needs a record that is both (e.g. an inline manifest in the frame for small objects).
   It changes the authority contract and is out of DF40's scope.
4. **Segment merging.** Each maintenance seal adds one segment file of ≥1 MiB logical (~300 KB stored). A store
   that seals often accumulates files that every open hashes. A merge (rewrite N small segments as one, same
   logical bytes, new descriptor generation) would bound the count. Not needed at the measured scales.
5. **Lazy segment verification.**
   - Opens hash every segment file (the DF39-equivalent boundary). A checkpoint open that never reads sealed
     bytes could defer this to deep verify, with a marker that the history is unverified.
   - This weakens open-time detection (LR16-005 territory), so DF40 did not do it.
6. **Dense J2 compaction.** J2 (grouped) journals are not sealable in DF40; they refuse a descriptor.
7. **Seal compression level.** DEFLATE level 6 → 9 gains 2–3% (`raw/dev-baseline.jsonl` screen) at ~2× seal CPU.
   Not taken.
8. **Hook-lane intermittent failure (pre-existing).** `TestFB03_ConcurrentSinksLinearizable` under
   `ZEROS3_G1_RETIRE_ALL=1` fails about 1 run in 5 when run alone repeatedly, on DF39 and DF40 alike (`raw/fb03/`).
   The test-only G1 hook retires chunk files without maintenance-epoch pins, so a concurrent maintenance pass finds
   a needed chunk gone and fails closed. A fix belongs to the G1 harness (pin through the epoch) or to the
   maintenance need-check (accept a servable authority body). Not done in DF40.
