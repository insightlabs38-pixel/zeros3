# LR681: release-data holdout for small-seal compaction

Use real file paths and up to 8 KiB of source bytes per entry from
four official zstd releases. Write 32 deliberately small seals.
Compare pairwise block copying with reframing the same verified
logical bytes through the native writer at 16 and 256 KiB. Deep
verify, all examined cursor fields, complete journal bytes and
sampled objects match. Timing uses the public cursor reader, which
opens a fresh shared Store per call over warm files.

| Candidate | Serialized history B | Allocated history B | Paired wall ratios at three older anchors |
|---|---:|---:|---|
| Stock | 100,685 | 135,168 | 1 / 1 / 1 |
| Pair-copy | 97,997 | 135,168 | .923 / .955 / .951 |
| Reframe 16 KiB | 85,799 | 90,112 | .907 / .987 / 1.095 |
| Reframe 256 KiB | 72,534 | 77,824 | .883 / .931 / .791 |

Pair-copy saved serialized bytes but no allocated bytes on this
holdout, unlike LR679's smaller synthetic-key fixture. Ordinary
256 KiB reframing saved 42.4% allocated history on the explicit
tiny-seal cohort and won at least five of seven pairs per cursor.
This is not evidence for routinely rewriting normal-floor seals.
LR682 tests the default 1 MiB seal threshold separately.
