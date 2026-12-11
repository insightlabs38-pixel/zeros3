# MA1207: price how spatially distributed persistence handles unseen revisits

Use pinned SQLite as a different archive from the MA1201 treatment with
curl as concurrent scan and zlib as warm peer. Compare stock and the
bounded half-share between archives with two head/tail bands, three
bands or five bands. Every band arm has the same per-range slot budget
and locked no-eviction write; the fetched ranges, RAM and verification
are unchanged. Use three alternating repeats at 2/3 MiB and both archives'
prefix, interior and tail paths. A distribution win must survive peer
and prefix costs and count exact GETs/bytes, not just reduce variance.
