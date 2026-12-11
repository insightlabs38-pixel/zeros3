# LR491: offline repack revisits verified ranges, but cache order matters

Trace-only DF71/72. Four actual offline replacements reopened with deep verification and exact sampled data. No proof, I/O policy or engine defaults changed. The [DINGO-inspired method](METHOD.md) traces physical file identity even across staging rename. Values below are logical file-wrapper bytes and modeled page fills, **not measured device traffic**.

| Fixture | Stage read | Publication proof read | Final liveness read | Exact distinct proof→liveness byte overlap |
|---|---:|---:|---:|---:|
| Small raw | 1.06 MB | 1.26 MB | 1.06 MB | 1.06 MB |
| Small coded | 1.68 MB | 0.78 MB | 0.77 MB | 0.64 MB |
| Wide raw | 16.81 MB | 16.85 MB | 16.81 MB | 16.81 MB |
| Wide coded | 16.80 MB | 5.62 MB | 5.58 MB | 5.58 MB |

Source staging itself had zero exact overlap with verification of the new output files, even where byte contents were equal. At 4 MiB, the captured order retains no modeled liveness page-fill savings on either wide case. Trying the most recent verified packs first, still in forward record order within a pack, changes model counts from 4,104→3,394 raw and 1,367→493 coded. At 8 MiB, stock order already retains all needed wide-coded pages but none of the wide-raw ones. The small cases fit at 4 MiB. This identifies a concrete scheduling experiment, not a reason to add an application cache or weaken the final proof. Real device and foreground controls remain necessary.

Rebuild the captured text from each trace using `base64 -d NAME.csv.gz.b64 | gzip -d > NAME.csv`; replay the four CSV files with `python3 summarize.py *.csv`. The recorded event time is order of completion, not measure of latency.
