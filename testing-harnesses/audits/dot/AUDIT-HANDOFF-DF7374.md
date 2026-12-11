# Dot artifacts on the DF73/74 baseline

Pinned reference: `6a060cad098a2347326645d02fff33bf072a0d93`.
Every artifact below was published on audit/dot only.

| Patch | What it changes | Best evidence or caveat |
|---|---|---|
| [MA1582 cold lifecycle](MA1582/RESULT.md) | Combined cold offload/upload, remote prefetch and disk-cache mechanics, and leaner read-index assembly | 88 exact signed reads in each normal/race mode; sidecar construction allocation fell 15–16% in isolation. |
| [MA1589 journal cursor proofs](MA1589/RESULT.md) | Right-sized scratch plus a single pass for two eligible unsealed proofs | 30%/22% median cursor CPU improvement on two long histories; same digests, same validation, existing sealed fallback. |
| [MA1599 combined short-run workspace](MA1599/RESULT.md) | Bounded per-response planning and lazy short-run read workspace | 13.6% fewer allocations beyond MA1596 on fragmented holdouts; contiguous path does not allocate the workspace. |
| [MA1605 multipart completion](MA1605/RESULT.md) | Reuses private loose and packed source buffers; retains ETag/proof scratch changes | 90–95% lower cumulative allocation on 12 MiB fixtures; unchanged reads, including verified offloaded cold control. |
| [MA1617 combined multipart listings](MA1617/RESULT.md) | Bounds part-number ordering and retains only the first flat upload page when beneficial | Exact signed pages after restart with 2,201 durable parts and 420 uploads; no new storage index. |
| [MA1624 combined opt-in multipart page and replay workspace](MA1624/RESULT.md) | Reduces page encoding, read and digest allocation; bounded verified replay roster and leaf reuse | Exact native pages across J2 restart; signed interleaving benefits without a new format. |
| [MA1626 oversized manifest encode-once](MA1626/RESULT.md) | Reuses verified serialized bytes on the file fallback; no placement change | Reduces transaction COPY allocation without moving a publication barrier. |
| [MA1627 ordered history prune planner](MA1627/RESULT.md) | Ports the validated ordered and projection paths without changing reports or durable frames. | Qualified on DF73/74; independent of the manifest spill and multipart patches. |
| [MA1631 dry-run GC path retention](MA1631/RESULT.md) | Does not buffer path strings when GC only reports. | Exact dry reports and unchanged apply and survivor checks. |

Use [MA1596](MA1596/RESULT.md) instead of MA1599 if only planning metadata reuse is desired.
Use [MA1602](MA1602/RESULT.md) instead of MA1605 if only ETag and post-proof reference scratch changes are desired.
Use [MA1612](MA1612/RESULT.md) instead of MA1617 if you want the earlier page optimizations without a bounded heap.
Use [MA1622](MA1622/RESULT.md) for the smaller whole-roster memo, or [MA1618](MA1618/RESULT.md) for page workspace improvements without replay memoization.
Use [MA1585](MA1585/RESULT.md) instead of MA1589 if only the
scratch-sizing change is desired. To take several independent
patches or a newer base, transplant the logic, generate one
producer source seal, and validate the resulting tree instead of
stacking separately stamped patches.

Held: smaller cold frames are a workload-dependent transfer/space
tradeoff ([LR525](LR525/RESULT.md)); persistent-page gap bridging
did not consistently improve latency ([MA1580](MA1580/RESULT.md));
inflater scratch splitting did not improve real mixed streams
([MA1590](MA1590/RESULT.md)). The backing tests and measurements
remain available for different workloads.
