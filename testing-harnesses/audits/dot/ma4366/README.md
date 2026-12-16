# MA4366: borrow SQLite member descriptors, not another digest array

On frozen DF117/118, preserve full role checks and same decoded
node and exact CAS reads. One actual encoded page shape and
synthetic repeated node rosters to isolate descriptor scale.

At 4,096 member rows and 64 reads, warm allocation 8.678 MB →
0.289 MB; fresh declared maps still cost 33.867→25.478 MB.
At 512 rows warm 1.337→0.289 MB, cold 4.489→3.440 MB.
Ordinary/race exact. Most remaining fresh-read bytes are not
this copied digest list. MA4372 separately isolates one-shot
declared-size lookup. No benchmark claim for remote serving
or particular real database cardinalities.
