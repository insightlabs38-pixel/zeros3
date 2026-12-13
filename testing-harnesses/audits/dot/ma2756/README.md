# MA2756: exact fused seals in native grouped append

36 actual append/write/reopen traces, including the two MA2744
shapes plus 10,000 short metadata records. All original and fused
group files, record winners and tombstones matched exactly.

Allocation improved in every pair: about 2.5%, 3.2%, and 15.8%
on the three shapes. The short-record fixture allocated 12.04
MB→10.13 MB. Whole elapsed/CPU did not reliably improve: the
short fixture was 1.13× wall on the paired median with three
wins and three losses. The 7× isolated MA2751 encoder gain is
not a whole-append speedup. Preserve the memory experiment,
but don't fold it into the qualified group bundle by default.
