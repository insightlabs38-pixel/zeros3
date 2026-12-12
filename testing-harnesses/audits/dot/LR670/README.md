# LR670: charge sparse reads and retention in the frame-group frontier

Follow-up to LR667 / [RubikFS FAST '26](https://www.usenix.org/system/files/fast26-huang.pdf).
Exact native frame programs within each of two orders (release-first, or
same path/frame across years). Evaluate up to eight adjacent programs under
a 32 KiB decoded block cap. Dynamic programming minimizes payload +
estimated directory plus a weight times sampled cold 4 KiB traffic. Every
eligible compressed group restores the same program bytes. Charge surviving
groups in full when older versions expire without rewriting; exclude remote
protocol overhead, format-specific indexes, and underlying base dependencies.
Pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.

At a common 0.05 weight release-first groups met the 1.25× sampled read cap
(curl 1.19×, nginx 1.12×, zstd 1.03×), but saved only 4.2%, 2.9%, 1.3%
payload+directory, under the preregistered 5% median. The aggressive
space-only groups cost 6.1–6.6× sparse traffic even in release-first order.
Cross-release grouping increased retained latest-only payload 1.59–3.73×
in the space-only lanes; release-first kept it at 0.87–0.95×.
None met all three preregistered bars (5% median saved, 1.25× cold range
cap each family, 1.05× latest-only payload cap each family).
Leave independent frames as stock; any further grouping should start from
explicitly bulk-read workloads with synchronized expiry, not default cold reads.
