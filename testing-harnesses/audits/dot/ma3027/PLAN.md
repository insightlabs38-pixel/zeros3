# MA3027 · Does one active reachability query protect foreground reads?

[Come Hell or Still Water (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-hu-chaolei.pdf)
reported separating competing work can protect I/O tails. Here
the mechanism would be ordinary admission, not their storage
scheduler: compare one active reachability query with the
current two on the qualified MA3021 portfolio.

Use a fixed burst of four signed queries and 48 signed ranged
GETs per wave, same fixture and same offered requests. Release
the burst when the first accepted query reaches its work
barrier. Compare process CPU, all offered GET p95, query
completion p95, and overlap on two Go processors. Clustered
and interleaved manifests are separate lanes; include A/A.
A queue that protects GET p95 at the expense of incomplete work
or materially worse query tails does not justify changing
the default. Record exact outputs and slot release.
