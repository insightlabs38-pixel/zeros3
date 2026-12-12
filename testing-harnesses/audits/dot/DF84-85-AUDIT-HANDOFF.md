# ZeroS3 audit: integrated DF84/85

Read-only source `1e8387833974f850320e4300b07b1a7cdcfc0d91`, engine `2c3f5c89579a6155faf6cfce667ff9c952576f7e`. All publication is under `audit/dot`. Root recovery checks 352 exact Git blobs with the [manifest](run-tools/df84-85-root-manifest.json). The [earlier handoff](DF82-83-REMOTE-HANDOFF.md) retains historical pins and independent patches.

- [MA2377](ma2377/README.md): qualified compatibility bundle for binary/sparse liveness, retirement hints, and whole-record index planning; 19 focus, 6 race and two builds.
- [MA2380](ma2380/README.md): independent exact-generation descriptor reuse. Pilot short-read opens fell from 43–95 to four, CPU mixed. Real recall/collect/re-offload lifecycle qualified.
- [MA2384](ma2384/README.md): optional MA2377 plus pipelined edge change. Real signed unaligned/canceled results showed 3→2 GETs with exact equal bytes in one fixture and parity in the other.
- [MA2382](ma2382/README.md): no change to windowed memory cadence. Skipping pair-site collection raised sampled peak memory 11–15% under tight control without dependable CPU benefit.
- [MA2385](ma2385/README.md): clean bounded grouping across verified bundle members qualified; pressure-test coordinator drain and both Linux builds passed. [MA2379](ma2379/README.md) records the signed whole-read 5/6→1 GET pilot at identical bytes.
- [MA2390](ma2390/README.md): standalone qualified snapshot-retention price refresh. Read the journal/event stamps from the mark start, not after the scan. Nine focused and four race checks plus both Linux builds passed; actual survivors and no-restart reclaim verified.
- [MA2389](ma2389/README.md): keep stock windowed envelope caching. A fixed share reduced charged bytes without reducing index builds; the smaller share increased actual allocations and sampled RSS on the constrained generated history.
- [MA2388](ma2388/README.md) observed exact DF85 compact ordering on physical sealed stores; [MA2391](ma2391/README.md) passed all 13 crash cuts and both Linux builds, independently of the price fix.
- [LR729](lr729/README.md) and [MA2393](ma2393/README.md)/[MA2394](ma2394/README.md): test exact compact transient and resident anchor layouts separately. Neither trial changes stored bytes.
- [MA2395](ma2395/README.md): check whether an exact liveness vector avoids resampling on unrelated marks; distinct from the certified refresh. [MA2396](ma2396/README.md): fix planner writer counts and separately price bulk append with unchanged piece digests.
- [MA2392](ma2392/README.md) qualified the integrated candidates (11 focus, 6 race, both Linux builds) without attributing additive gains. [Resume notes](run-tools/DF84-85-RESUME.md) distinguish completed checks from disposable build outputs.
