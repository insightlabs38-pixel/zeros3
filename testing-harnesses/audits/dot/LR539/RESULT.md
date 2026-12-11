# LR539: fixed-page prefix reuse on repository path keys

[An Evaluation of B-tree Compression Techniques, VLDB Journal 2026](https://link.springer.com/article/10.1007/s00778-025-00950-8)
compares shared page prefixes and compact key representations.
A [PostgreSQL proposal from October 2026](https://www.postgresql.org/message-id/at-01F1wsXLRH0qo%40floki)
also treats leaf-prefix compression as workload dependent.

Model DF77/78's 16 KiB page target and 16-row restart interval.
Use 9,603 paths from pinned curl, Git, jq and nginx trees. Keep
stock page boundaries and directory full keys; charge the extra
prefix header, varints, restart offsets and opaque 45/72/128-byte
row payloads. Check exact key reconstruction. This bounds a
local encoding idea, not actual filesystem allocation.

At 72-byte payloads, a full page prefix saves 0.55–1.31% of
modeled bytes on individual trees and 0.74% across four buckets.
Adding a long common deployment prefix raises it to 5.37%;
capping the reused prefix at 32 bytes gives 2.11%. Across the
four unmodified path sets and all payload sizes the maximum is
1.86%. Hold a new format. The deep-key case is a specific future
test only if such keys dominate physical checkpoint bytes.
