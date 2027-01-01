# DF255 state

- Status: **DF255_ACTIVE**. Integrator, publisher and sole final qualifier of DF252-DF255.
- Owner token: df255-7737179c39ad. Lease claimed 2027-01-01T12:04:21Z, expires 2027-01-01T16:04:21Z.
- Baseline pin: research/next 7498f738db0ae013e84d3e32864b54b44660912d (DF248_COMPLETE DF249_COMPLETE DF250_COMPLETE DF251_COMPLETE
  DF248_DF249_DF250_DF251_INTEGRATED, all leases released), engine blob c6317f4a.
  Gates there (DF251 raw/gate.txt): fast PASS 274 s, authority PASS 1346 s, each on its first run.
- Predecessor slot DF251: DF251_COMPLETE, released. No recovery needed.

## Selected scope (section 16zz14, after DF251's 16zz13; peers' sections keep their own numbers, I renumber on integration)
Measured on the pin (SIFT 90,000 x 128, 4 generations, history in remote packs, 30 ms, 60 MB/s a stream, empty caches): nothing in 16zz10-16zz13 knows of
remote packs. A walk at an old generation is 42 GETs one after the other for 1.2 MB (1.36 s), the exact way 142 GETs (1.30 s). In memory the exact way takes 1.6 ms and the
walk that mode auto takes unasked 7 ms. Map nodes are always local (volMapTier): what a route will fetch can be priced before a byte is read.
1. **Residency and price** of every route from the map alone: in memory, in the page or disk cache, local, remote; requests as they will be merged; link as measured.
2. **Planned reads** of blocks, code pages and candidates' blocks (remotePlanner), and a **budget** of remote bytes and requests: refused before, held during.
3. **Exact by codes**: all codes give a lower and an upper bound of every distance; only rows that can be among the k are read; the answer is complete (VA-file, Weber 1998).
4. **Choice** by price among exact, exact by codes and the walk at a measured recall; explained; the answer names source and index generation with commitments.
5. **Vector snapshots**: a generation with the index generations that answer for it kept, archived and restored as one (a capture), asked by its name, never by the newest index.

Not mine, wanted from peers: DF252 how pages of a walk are read in rounds; DF253 codes (I need `least`/`most` bounds of a distance from a code); DF254 builds and refreshes.
Seam used: annGraph.vertPage/linkPage/load(key, *annIO), AnnReader, vecTasks/Nearest, annUsable. A new representation joins as one more route with a price and a run.
