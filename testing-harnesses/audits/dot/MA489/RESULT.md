# MA489: same-binary CPU labeling placebo
Four ABBA rounds use one exact canonical compiled test binary with identical data and settings under both labels. Fifty-six groups of 24 exact, no-GC ranges per width/label. Median CPU differs by +4.35% (16), −1.96% (128), −2.99% (1,024) between B/A. Allocation volumes and counts are exactly identical in the paired medians. This measures drift in this setup, not a correction factor or a guarantee that smaller movements are meaningless. [Raw](raw).

Long receipts in `raw/` use `base64 -d file.gz.b64 | gzip -dc`.
