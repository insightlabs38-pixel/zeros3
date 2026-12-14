# LR835 · Separate the A-error critical path from normal fanout

[The Tale of Errors in Microservices, SIGMETRICS 2025](https://doi.org/10.1145/3700436)
distinguishes errors on a request's critical path from ones
that need not block its result. [Come Hell or Still Water,
NSDI 2026](https://www.usenix.org/system/files/nsdi26-hu-chaolei.pdf)
shows that aggregate percentiles can obscure important
per-workload delays. [When to Hedge, NSDI 2021](https://www.usenix.org/system/files/nsdi21-primorac.pdf)
warns against paying redundant work without measuring useful
latency. ZeroS3 diff is not hedging: successful comparisons
need both distinct descriptors; a definitive A error does not.

Run `python3 model.py >result.json`. Sixteen synthetic
scenarios of 30,000 requests compared eager join, eager cancel,
and serial. All 480,000 cases were evaluated with the
same fixed result classification and A-error precedence. At rare
A errors, the conditional error tail improved even when the
overall p99 barely moved. Serial incurred extra normal
latency. With slow cancellation the caller can still return
early but the peer may remain occupied longer. This model
assumes transport cancellation and does not estimate a
production error rate or use the authors' trace data.
MA3018 measures the path separately using signed local HTTP.
