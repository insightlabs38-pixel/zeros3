# MA3295: Attribute signed multipart stalls to the right lock

MA3287 measured shorter capture holds but did not observe tails in the
commit-stage lock. A signed upload also calls requireUpload under Store.mu
before reading its body. Test that earlier wait separately, without
instrumenting ordinary builds or changing lock ownership.

Compare stock/detached/reserved/duplicate-stock, 32,768 captured sessions
at sparse and dense occupancy. Give 40 signed independent part requests
fixed, staggered deadlines and at most four active clients, with and
without concurrent marking. Record start padding, scheduled-to-response,
admission and commit waits, capture hold, GC count and stop-the-world
time. Verify every ETag plus all 40 committed part identities. Report
loopback/native controls, not a production latency guarantee. Preserve
negative evidence if mark lock is not where the tail is spent.
