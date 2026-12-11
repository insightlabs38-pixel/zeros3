# MA1577: build the same read sidecar with fewer allocations

Use actual 16 and 64 KiB cold packed holdouts from MA1572. Require
byte identity with the incumbent at object offsets 0/10,019.
Five interleaved sets of eight certified builds per arm and cell;
480 exact sidecar builds. Each build still hashes the whole pack
body, checks raw record hashes and validates the blocked tables.
Packs with no read index are excluded from timing.

| Width, alignment | Incumbent allocated B | Direct output allocated B | Direct + size reuse allocated B | CPU ms; incumbent / direct / both |
|---|---:|---:|---:|---|
| 16 KiB, aligned | 6,586,176 | 5,509,072 | 5,472,064 | 59.7 / 59.7 / 62.7 |
| 16 KiB, offset | 6,586,176 | 5,509,056 | 5,472,080 | 60.7 / 54.0 / 55.7 |
| 64 KiB, aligned | 6,163,392 | 5,217,856 | 5,180,480 | 55.8 / 52.9 / 55.1 |
| 64 KiB, offset | 6,163,392 | 5,217,856 | 5,180,480 | 52.6 / 52.8 / 52.0 |

Medians for eight-build batches. Direct read of the table and cited
dictionary into the final output saves 15–16% allocation bytes at
identical reads. Remembering lengths to skip duplicate header reads
cuts calls about 20%, but buys only another 0.7% of allocation
and has mixed CPU vs direct output. Qualify the smaller direct
output patch alone; no whole offload latency claim.
