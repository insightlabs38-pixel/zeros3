# DF100 ideas (later work only)

- **Byte-bounded checkpoint publication (LFS roll-forward bound).** The live consolidation trigger counts
  distinct overlay rows (2^18 floor), so an overwrite-heavy store (lab: 440k puts on 40k keys, 91 MB of
  journal, 80k distinct rows) publishes no checkpoint before a restart, and every open replays the whole
  journal (0.6-1.0 s, 270 MB allocated). A rows-based debt trigger was measured and reverted
  (raw/ab-history-debt-rejected.txt: one extra publication, reopen 0.94x) because checkpoint load scales with
  retained versions, not rows. The sound rule is Sprite LFS's: publish when journal bytes since the
  checkpoint reach k times the checkpoint's bytes, which bounds both replay (k loads) and write
  amplification (1/k). It needs the journal end on the mutation path without taking Journal.mu inside
  apply, and a write-amplification study for deep histories; it is namespace-engine policy, beyond DF100.
- **Ordered batch restore commit.** With the witness in the commit, a same-store restore still pays about
  one serial round trip per key (6.5 ms/key at 5 ms RTT, raw/ab-restore.txt); the describe pipeline alone
  would allow about 0.4 RTT/key at width 8. The existing native batch commit runs items in parallel, so it
  cannot keep publication order or the per-entry witness. An ordered batch (items committed in order, the
  session witness checked before each, per-item outcomes) needs a new endpoint and a lost-reply rule that
  keeps per-entry outcomes equal to the sequential restore; DF99's authority import-batch lost-reply
  resolution, once published, is the natural base.
