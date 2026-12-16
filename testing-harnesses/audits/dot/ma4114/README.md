# MA4114: clean scoped model writer window reuse

Exact pristine owner DF110/111 aad58753eed8bee18da5e77d9fccb7a55d18a853,
no preexisting audit patch stack. Two private windows per reader:
fill the entire raw slice before hashing or XOR, and reuse the output
only after it is consumed. This changes no serialized width, bytes,
default cutoff, proof or range reader.

Native replay published a real depth-two model, verified its XOR
residual, retired a base version and matched current signed whole and
partial output after GC/repack/reopen. Eight independent writers each
verified the two-window bound. Normal 4/4; race 2/2 selected detailed
witnesses; owner lifecycle and producer checks normal. Both Linux
builds and exact patch/inverse verified.

The independent [MA4086 direct screen](../ma4086/RESULTS.md) measured
1.05 → 0.52 MB allocations on 512 KiB real BF16 without a base, and
10.49 → 0.53 MB on a generated wide unanchored stream. This seal
qualifies lifecycle and ownership only, not those numbers as signed
storage allocation, throughput, or peak memory. Range-copy changes
remain a separate patch and test in MA4116.
