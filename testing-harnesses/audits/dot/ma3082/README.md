# MA3082 · Signed small-cache concurrency

78,000 signed HEAD/LIST observations matched exactly across ordinary
and strided spans, at one and 12 clients, on 101 real namespace pages.
Control A/A kept the original placement. Four, two and one shard all
removed the clustered HEAD's warmed misses at explicit 1 MiB:
45→0 with one client and median 339→0 with 12.

With 12 clustered HEAD clients, four shards had p95 ratio 0.81
against stock, with four of five pairs faster; changed-nothing A/A
was 1.17. Other HEAD/LIST lane timings were mostly mixed or near
the unchanged controls. Four shards are the next candidate because
they retain that residency benefit without moving all cache hits
under one lock. Scope only the explicit 1 MiB budget; no default
or general signed speedup claim. MA3088 is the clean qualification.
