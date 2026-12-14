# LR836 · Admission is not a free tail-latency win

[Come Hell or Still Water, NSDI 2026](https://www.usenix.org/system/files/nsdi26-hu-chaolei.pdf)
separates competing work in a production block store. Test
the narrower question for ZeroS3: would limiting concurrent
introspection queries protect foreground reads, at what cost?
[When to Hedge, NSDI 2021](https://www.usenix.org/system/files/nsdi21-primorac.pdf)
motivates holding offered work fixed instead of making more
requests to improve one tail. This experiment issues no hedge.

Run model.py. Each profile simulated 24 traces of 4 queries
and 48 foreground GETs with two CPU workers, one/two admitted
queries, and either nonpreemptive work or a simple 2 ms
time-slice queue. All 14,976 modeled jobs across both arms
finished; no query was dropped. Model does not simulate Go
scheduler, kernel I/O, hashing, GC, network or actual SLOs.
MA3027 checks both tails on the real signed native server.

Results are one-slot/two-slot median ratios, although keys use
the original metric names. Nonpreemptive modeled GET p95 was
0.016–0.336×, versus 0.203–0.544× with time-slicing. Query p95
rose to 1.62–1.82× across both models. The native matrix did
not establish a reliable GET-tail improvement above A/A.
