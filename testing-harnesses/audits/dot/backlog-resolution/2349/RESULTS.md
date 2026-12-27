# Exact actual native signed full/thin replication and conservative fallback
Second corrected DF231 native reference build/panel0. Two prior receipts preserved (initial unused import, first panel incorrectly expected full authority mode from ordinary budgeted cold replica). Explicit full signed export/import and actual budgeted cold/warm/missing-base/ordinary replicate now separately exercised under existing semantics, full source/destination exact original bytes and native proof.

| Lane | Native uploaded bytes for 2,097,152 logical bytes | Authority import |
|---|---:|---:|
| explicit full signed | 2,106,385 | 1 |
| cold ordinary fallback | 2,097,152 | 0 |
| warm thin (seed signed full 2,105,103 bytes separately) | 4,504 | 1 |
| missing named base ordinary fallback | 2,097,152 | 0 |
| ordinary | 2,097,152 | 0 |

Depth3 actual fixture. Thin marginal transfer is 0.215% of ordinary payload after exact eligible recipient seed. Cold and missing named base correctly choose ordinary; explicit full is separate operation. No new authority protocol, no claim that thin beats ordinary including first seed, and no latency claim from one loopback panel.
