# LR155 complete: native front coding is already close on page keys

**Missed the format-change gate.** Compared common page prefix, delta-coded shared-prefix lengths, delta plus short packed length pairs, and 16-row restarts. Baseline key lanes are extracted from original native ZMP1 wire bytes and match the model byte-for-byte. Exact keys compare at every ordinal. Models preserve native page boundaries and all value/dictionary bytes, charge a new mode byte per page, and do not claim compatibility or account for rewriting dependent roots.

270 measurements across a Git tree and four generated histories. The strongest packed mode shrinks isolated key lanes by 2.45–24.33%, but those lanes are a minority of page storage.

| Fixture | Baseline whole bytes | Packed pairs whole bytes | Saving |
|---|---:|---:|---:|
| Git | 487,323 | 484,857 | .51% |
| Prefix window | 1,505,807 | 1,498,112 | .51% |
| Alternating families | 1,323,831 | 1,316,070 | .59% |
| Narrow tail | 159,396 | 157,448 | 1.22% |
| Long prefix | 1,570,099 | 1,554,441 | 1.00% |

Common prefix or delta alone helped only long-prefix data (.49%). Restart windows raised modeled bytes 0.97–7.43% before an optimistic zero charge for access offsets. The packed mode's short key-only timings are preserved but do not measure Store scanning. Rounded 4 KiB bytes fell only 4–32 KiB across these fixtures. Keep the current format; use measured page-level contribution to decide if a more complex layout is worth replaying. No default, no runtime change.
