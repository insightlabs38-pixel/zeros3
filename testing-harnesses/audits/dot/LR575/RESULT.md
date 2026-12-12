# LR575 | Charge verified proof setup through actual pack turnover

Replay twelve ordinary retention cycles per fixture (real versioned release and controlled shifted ZIP): write, prune to one predecessor, repack, reopen and send ten signed 4 KiB requests in each arm. Compare no index, build for every current pack, and build after that exact immutable pack returns in a second observation. Drop indexes for retired packs; full verified raw setup is from LR572 with stock fallback on mixed codecs; the signed reader is LR569. No persistent index or cache policy is changed.

| Fixture | No index | Eager | After a second observation |
|---|---:|---:|---:|
| Natural release | 11.23 MB | 18.06 MB | 14.55 MB |
| Shifted ZIP | 11.16 MB | 7.60 MB | 8.88 MB |

Totals include file-returned setup and response bytes, not device bytes or wall time. All 720 signed replies match. Eager's natural-release slower economics were due to 15.90 MB of proof setup; its response reads alone fell to 2.16 MB. The same policy paid for itself on the shifted fixture because more indexed bytes stayed useful against established packs. Hard-coded age or immediate build isn't portable. Keep the option of learning proofs during ordinary verified reads or generating them during already required pack verification.
