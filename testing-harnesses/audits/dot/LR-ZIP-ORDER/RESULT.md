# LR-ZIP-ORDER: archive entry locality is useful only if the producer disrupts it

Generated STORE-only ZIP envelopes from three releases each of curl, nginx and jq. Each used release tar entry sequence or an intentionally shuffled order. Body and archive metadata were priced with native ZeroS3 CDC and record encoding, and shifted entry offsets were charged. All 54 shadow reconstructions reproduced their exact original ZIP bytes. This is an estimate of retained record bytes; not an allocated-store or DEFLATE-format result.

| Family | Producer order | Three-release baseline | Stable path change | Digest-order change |
|---|---|---:|---:|---:|
| curl | catalog sequence | 3,789,916 | +0.11% | +2.73% |
| curl | shuffled | 3,899,271 | -2.61% | -0.07% |
| nginx | catalog sequence | 2,992,994 | +0.15% | +13.34% |
| nginx | shuffled | 3,395,197 | -11.57% | +0.05% |
| jq | catalog sequence | 713,149 | +0.08% | +2.39% |
| jq | shuffled | 733,487 | -2.66% | -0.41% |

Reordering the existing catalog sequence adds roughly 0.08–0.15% for path order and 2.39–13.34% for digest order with all three versions. Path order recovers 2.6–11.6% only in the intentional producer-drift experiment. Do not add explicit positioning or change the default ZIP representation based on this. Prefer stable producer ordering if the user controls the archive builder; reconsider the format only when independently collected producer churn is material. The single-release and last-two-release values and exact archive SHA-256s remain in the receipts.
