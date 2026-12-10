# MA767: Native paged publish without a discarded frame

Review add-on after exact MA754 on closed DF63. Serialize the canonical native payload once. The paged index gets the SHA of the exact header, payload and CRC from that payload without copying a full frame. The ordinary legacy and explicit fallback paths still write the same frame; import still hashes or reuses its exact original frame rather than re-encoding it. Page/root publication order unchanged. No on-disk savings: the eliminated copy was never written.

| Equal-input native confirmation | Allocated bytes | Process CPU | Wall |
|---|---:|---:|---:|
| 960 entries, reused pages | 0.696 | 0.916 | 0.937 |
| 960 entries, distinct new pages | 0.634 | 1.077 | 0.978 |
| 960 entries, legacy | 1.000 | 1.018 | 0.974 |

Same original fixture cloned into two independent test stores; identical per-round keys/descriptors; checked stored bytes after each pair; nine alternating rounds. Two forced GCs then equal serializer warm-up outside measurement, one P for the controlled confirmation. Allocation improvements in both paged arms held 9/9 after warm-up. **Fresh page CPU was not better**: the candidate lost in six rounds and the median was 7.7% higher; wall variation was large. Evaluate this as an allocation tradeoff, not a default CPU optimization. First unequal-key pilot and paired-but-variable warm-up traces are included for comparison, not pooled.

Six focused Linux amd64 race tests passed, including ordinary/fallback/empty/legacy publication, exact portable bundle/index, randomized sweep, restore-session count, and producer identity. Exact zero-fuzz patch reapplication verified. Source SHA-256 `067d2861bdd16991c559ae3805f38217964db09b0593164e774e35550f627bd7`. No full-suite or production claim. MA766 is a separate sibling add-on to MA754; do not combine and reuse the measurements without qualification.
