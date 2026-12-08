# LR304: real default source packs do not justify a new index format
Validated closed DF51 native storage from two adjacent releases each of curl, nginx and jq. Current objects, snapshot and history passed deep or exact native checks. Seven physical packs carried 13,116 real records, all raw through the default active-segment route. Each projected layout reconstructed every actual record offset exactly. The stored bytes and denominators are measured; the alternate row sizes are a charged calculation, not a rewritten engine.
| Family | Actual packs / whole-store bytes | 45-byte direct rows, whole-store savings | 64-row anchors, whole-store savings |
|---|---:|---:|---:|
| curl | 4 / 39,134,964 | 0.195% | 0.303% |
| nginx | 1 / 8,693,562 | 0.084% | 0.130% |
| jq | 2 / 6,716,524 | 0.122% | 0.189% |
Even the most aggressive anchor model is only 0.13–0.32% of pack bytes, U64 fallback was not needed on these packs, and true random lookup could inspect up to 63 preceding lengths. No latency claim. LR2's earlier small-record ceiling did not transfer to these authentic populations. No index format patch; do not repeat with another succinct offset transform on the same geometry to chase a few bytes.
6,482 actual raw inline manifests were exported with their full SHA checks for a bounded metadata compression follow-up: 1,522,074 / 144,471 / 160,996 stored payload bytes, or 3.89% / 1.66% / 2.40% of the full store. Their exact bytes are reproducible from the published corpus recipe; the branch carries hashes and logs only. A valuable threshold for metadata coding therefore requires both a high ratio and acceptable direct random-read cost, particularly on jq and nginx.
