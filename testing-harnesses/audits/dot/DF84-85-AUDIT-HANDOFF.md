# ZeroS3 audit: integrated DF84/85

Read-only source `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. All publication is under `audit/dot`. Root recovery checks 352 exact Git blobs with the [manifest](run-tools/df84-85-root-manifest.json). The [earlier handoff](DF82-83-REMOTE-HANDOFF.md) retains historical pins and independent patches.

- [MA2377](ma2377/README.md): qualified compatibility bundle for binary/sparse liveness, retirement hints, and whole-record index planning; 19 focus, 6 race and two builds.
- [MA2380](ma2380/README.md): independent exact-generation descriptor reuse. Pilot short-read opens fell from 43–95 to four, CPU mixed. Real recall/collect/re-offload lifecycle qualified.
- [MA2384](ma2384/README.md): optional MA2377 plus pipelined edge change. Real signed unaligned/canceled results showed 3→2 GETs with exact equal bytes in one fixture and parity in the other.
- [MA2382](ma2382/README.md): no change to windowed memory cadence. Skipping pair-site collection raised sampled peak memory 11–15% under tight control without dependable CPU benefit.
- [MA2385](ma2385/README.md): clean bounded grouping across verified bundle members in qualification. [MA2379](ma2379/README.md) records the signed whole-read 5/6→1 GET pilot at identical bytes.
- [MA2381](ma2381/README.md) and [MA2383](ma2383/README.md) test whether snapshot retirement stales an active segment rent price, then a generation-aware control if proven. [MA2386](ma2386/README.md) and [MA2387](ma2387/README.md) cover DF85 small-pack planning and DF84 pool retention respectively. Pending native evidence.
