# 1014 — actual native pack pricing and independent Brotli holdout

All six actual Arrow-produced Parquet sources (three earlier LogHub sources plus fresh OpenSSH/Spark q5, historical Go q7 and Zookeeper/BGL q9 tables) passed complete native reconstruction and exact authenticated component identity. 203/388 actual Brotli pages matched ordinary one-final-block native predictor; no unsupported compact command reconstruction among them. Every compact sidecar matched original command struct, compressed payload and independently decoded body. Actual test frame carries both full plain/output SHA-256 identities, producer parameters and lengths, not just an illustrative 16 bytes. Existing native price chooses sidecar vs direct original page per record. Unique exact bytes then encoded into actual staged native ordinary and native-cold pack builders and full physical pack verification; both writer settings yielded identical measured sizes.

| Source | Eligible pages | True original-page pack | True all-framed pack | True selectively framed pack | Selective saving | Native replay / compact replay (2 repeats) |
|---|---:|---:|---:|---:|---:|---:|
| small | 3 | 964 | 1,006 | 932 | 3.3% | 0.597 / 0.219 ms |
| large | 46 | 91,681 | 75,003 | 74,315 | 18.9% | 62.48 / 14.49 ms |
| mixed | 14 | 79,394 | 69,020 | 68,879 | 13.2% | 89.87 / 13.40 ms |
| fresh logs q5 | 32 | 36,725 | 27,307 | 26,906 | 26.7% | 31.76 / 6.72 ms |
| fresh Go q7 | 88 | 178,517 | 122,502 | 122,413 | 31.4% | 123.39 / 29.60 ms |
| fresh logs q9 | 20 | 83,051 | 69,960 | 69,516 | 16.3% | 99.60 / 11.32 ms |

154 pages locally selected compact mode; exact dedup on real packed records included. Actual aggregate across six separate staged packs 470,332→362,961 B (−22.8%); fresh independent corpora also material gains. Native full producer replay vs compact framed reconstruction balanced pairs aggregate 407.68→75.74ms (~5.38x). This is not whole file/storage savings versus existing tiny native replay recipes, nor direct cached whole-page read latency; it is the tradeoff between **additional** read-hot exact page material and an additional compact acceleration record retaining native canonical plain bodies. No cache or provider I/O timing in these measurements. Sidecar frame test compares actual original payload identity and command vector held as independent proof oracles; independent parsed sidecar replay without those originals is a separate prerequisite. Actual record storage verified in test-owned scratch staged packs, no production format, no authority changes. New held-out fixtures and their generation/source SHA receipts included.
