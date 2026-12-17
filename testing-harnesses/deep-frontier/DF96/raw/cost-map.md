# DF96 cost map (zeros3.go at baseline 2cb714ae; code-read, then measured where noted)

Lim = GOMEMLIMIT. Classes: H = Go heap, D = disk file, PC = OS page cache. "Bg fill" = background readers fill it.

| consumer | owner / lifetime | unit, bound | Lim? | policy | class | freshness | measured (holdout-p0 optimize, 4 procs) |
|---|---|---|---|---|---|---|---|
| chunkCache (ccache) | Store / open-close | len+128 per clone; 32 MiB hard, 16 shards | no | 2nd-sighting door, CLOCK, adaptive throttle, 30 s revalidate | H | epoch purge (verify), DF50 dropTagged | 31-38 MB at peak, ~86% optimizer clones (bytes.Clone under manifestBytes); 2.9k admits, 2.4k evictions, throttle 2 |
| manifestCache (mcache) | Store / open-close | charge(served form); 32 MiB | no | CLOCK + single-flight | H | 30 s revalidate, purge | 96-226 misses per optimize; small |
| nsPageCache | nsState / open-close | page bytes; 32 MiB | no | LRU 16 shards | H | generation-keyed, CRC | not on these paths |
| xdProgCache | Store / open-close | prog size; 16 MiB | no | LRU + ghost FIFO, single-flight | H | gen purge, DF50 | serving only (pc set in authOpenServed) |
| B9 winCache | Store, opt-in | 16 KiB windows | no | SLRU + ghosts | H | CRC on hit | off by default |
| rgWinPool | rgGraph / pass | src cap, 8*idx, blob; min(384 MiB, Lim/4), soft (borrowed pair floor) | yes | rank x<s<p, LRU-release | H | content SHA; closed at pass end + FreeOSMemory | windowed (kub) only; peak RSS 2.8 GB on kubmix (DF84 trade-off) |
| authWinCache (planning sources) | rgGraph/authMigrator / pass | decoded bytes; planSrcLimitCap(clamp(4*largest,96,160 MiB)), Lim/8 floor 48 MiB | yes (DF94) | LRU + single-flight, borrowers unaccounted | H | (sha, gen, off) | 96-152 MB live of manifestBytes (cache + workers' borrowed sources); src hits 10.8k, misses 3.0k |
| authIdxCache | rgGraph / pass | 8*table + cap(base); 48 MiB | no | LRU, Once per key | H | content SHA | 40 MB live (base slice counted though wc holds it) |
| rgPlanCache (DF54) | rgBuild / pass; dir persists | file blocks; 256 MiB | no | mtime LRU, pass-unused first | D+PC | producer identity + CRC | **put allocated a fresh flate writer: 3.5 GB of 18.5 GB pass allocation** |
| rgProgBudget / rgPredictBytes | rgGraph / pass | 16 B/op; 32 + 32 MiB | no | first-come | H | pass | keepProg 29-36 MB |
| rgPreEst ops / tri (warmPass) | rgGraph / warm block | dwDcoreOp 56 B/op, **uncharged** | no | none | H | block | **136-210 MB live: largest consumer** (DF95 interface note) |
| verifyReuseBudget / byteGate / authPiecePool | verify pass | 64 MiB, Lim/8; pool budget/2 | yes | Belady plan / LRU | H | pass, fresh reads only | DF87/88 measured; never touches ccache (newAuthScanCtx) |
| authCtx pieces / spans / vp | per ctx | 8 (served), 2 (scan), 1 (readerAt), 32 MiB (plan, proof) | no | LRU, flights | H | ctx | plan ctx pieces + ccache clone = 2 copies before DF96 |
| remote pages / remoteDiskCache | remoteStore / open-close; disk persists | 64 MiB / 1 GiB | no | LRU / file LRU | H / D+PC | header+digest / CRC slot | same page in RAM, disk, page cache by design (not measured: no remote rig) |
| snapMemo + root tables | Store | 64 MiB roots, 1 Mi pages | no | refuse past budget | H | frame/page SHA re-hash each read | DF89/93 |
| authCache | Store | 0 (off; tests only) | no | FIFO | H | content key | unused |
| markMemo / journalProbe | Store / pass | 64 MiB / 256 MiB of I/O | no | rotation | H / I/O | dropped on issue | maintenance only |
| pipe slots, bulkBudget, packWBufPool, pipeBufPool, authSketchBufs, xdOpScratch | request / process pools | 8 MiB in flight per stream, 64 MiB bulk, 256 KiB buffers | no | gates / sync.Pool | H | n/a | transient; pipe stream slots GOMAXPROCS/2 (C3 negative) |

GOMEMLIMIT readers: verifyReuseBudget, verifyBodiesDeep (wide bodies), followSoftLimit/runAuthority (set it), planSrcLimitCap,
rgGraph.winPool. Duplicate residency observed: (1) planning source (whole object in authWinCache) + its chunks cloned into
ccache by the same load; (2) planning authCtx pieces + ccache clone; (3) remote RAM page + disk slot + page cache (by
design). Persistent plan data (D) and page cache (PC) are not summed with heap above.
