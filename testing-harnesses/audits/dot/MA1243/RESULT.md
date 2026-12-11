# MA1243: known-key dispatch lead holds on real native pack files

**Outcome: timing signal, not a production speedup.** Repeated MA1237's two ReaderAt schedules on two native sealed pack geometries. Fixture records use pinned nginx, jq and SQLite archive-derived bytes with unique record prefixes. Both schedules used the actual pack identity as the destination key, the same whole pre-proof, cap, signed completion and complete readback. Four crossed pairs for each physical pack.

| Physical pack / local delay | Parts | First dispatch median, prepass → overlap | Paired completion ratios |
|---|---:|---:|---:|
| 38,817,520 B / 0 ms | 3 | 55.7 → 23.0 ms | 0.864, 0.336, 0.950, 1.072× |
| 84,978,800 B / 2 ms | 6 | 117.5 → 23.7 ms | 1.020, 0.932, 0.425, 0.363× |

All 16 uploads matched independent physical pack SHA, signed HEAD and full remote readback, with exactly two source passes during upload and the same declared PUT bytes. The capped request overlap was actually three and four, respectively. Every overlap arm dispatched earlier. Completion time crossed parity at both sizes, and the larger geometry and added delay were not factorial factors, so the reports do not estimate a delay effect. No meaningful process allocation improvement beyond the original reader-backed path. The initial preflight used staging filenames, which native pack verification correctly rejected; the sealed-name control fixed the fixture before any measured upload. No change to content-addressed bundle naming, retries, or engine behavior.
