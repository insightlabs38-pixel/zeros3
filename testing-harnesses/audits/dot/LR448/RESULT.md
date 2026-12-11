# LR448: price requests, bytes and persistent writes separately

The November 2026 [direct-access OLAP comparison](https://arxiv.org/html/2611.33977v1)
distinguishes fixed request cost from transfer cost (§4, §5.3); its latency
model is not transferable to ZeroS3 loopback. The October 2026
[size-aware cache study](https://arxiv.org/html/2610.21035v1) tests segmented
eviction and OHR, but explicitly excludes admission, delayed hits and
latency (§7). Neither justifies evicting ZeroS3's entire warm peer file to
admit a different partial object.

[CAPSULE](https://www.sigmetrics.hosting.acm.org/opentoc/acm26_vol10_issue1_toc.html)
clusters block addresses for predictive fetches (publisher abstract plus
[author artifact](https://github.com/imagesid/capsule); PDF unavailable in
this pass). ZeroS3 already learns the exact current compressed record
span before prefetch: the uncertainty here is whether to *persist* what
was fetched for the next signed request, not what current span to fetch.
[Baleen §3.6](https://www.usenix.org/system/files/fast24-wong.pdf) treats
the range covering every access in a future episode as an offline bound.
MA1194's fixed head/tail split uses no hindsight; its tail wins do not
imply it covers coherent interior revisits. Seneca's
[FAST 2026 paper](https://www.usenix.org/system/files/fast26-desai.pdf)
can resample interchangeable data within training batches; signed
ZeroS3 ranges aren't interchangeable, so that mechanism doesn't transfer.

Reprice the exact MA1194 native counters from scan through both return
passes (warm-up excluded). At both limits a split dominates stock in
these *three counters* across all return lanes, but cannot keep the
peer. Reject-all improves all three counters for a peer return (fewer GETs, bytes
and writes) and trades fewer writes for 15–17 extra GETs / 442,368
extra bytes on a prefix return. Pingora at 3 MiB rejects all and pays
+6 GETs / +201,385 bytes for 161 fewer slot writes on tail return; at
2 MiB the same decision saves 18 GETs, 486,743 bytes and 97 writes.
A request-count-only or byte-only win doesn't establish a write-budget
or server-latency win, and equal configured caps are not equal resident
bytes. Use the replay output to apply deployment weights, not to pick
a default for a trace mix we haven't observed.

Next use concurrent readers, a same-archive interior control, and actual
eviction reasons before testing a learned or segmented persistence rule.
