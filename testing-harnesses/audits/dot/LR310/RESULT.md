# LR310: signed serving does not reproduce the curl short-range loss

At the pinned MA632 base, the LR307 experimental raw-hot implementation was tested with real warmed SigV4 localhost GET/206 service, two opposite arm orders on CPU 0 and 8, and untouched raw / raw alias controls. All 24 arms passed: 24,576 measured signed requests in total, each with an exact expected payload, and the range requests with verified response status and Content-Range. All paired native content/storage checks also passed. See PLAN and both receipts.

| Family | Raw A/A range p95 (alias/raw) | Stock selective range p95 (vs raw) | Private raw-hot range p95 (vs raw) | Raw-hot signed measured CPU (vs raw) |
|---|---:|---:|---:|---:|
| curl | 1.13 / 1.05 | 0.97 / 0.79 | 0.88 / 0.60 | 0.91 / 0.93 |
| nginx | 1.03 / 1.21 | 0.99 / 1.36 | 1.01 / 1.10 | 0.94 / 0.98 |
| jq | 1.17 / 1.19 | 1.07 / 1.14 | 0.92 / 0.99 | 0.99 / 1.04 |

The curl loss reported by the direct Store wrapper in LR307 did not reproduce in these signed runs. No general latency improvement follows: full-GET p95 was mixed, including jq raw-hot +27% on CPU 0 versus +15% for its raw alias. These single-process localhost samples do not measure concurrent, production cold-cache or WAN effects. Do not promote a tiering default or attribute the earlier result to a particular cause. MA635 isolates a specific native warm-range allocation rather than inferring microarchitecture from this transport result.
