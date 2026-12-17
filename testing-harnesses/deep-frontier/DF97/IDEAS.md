# DF97 ideas (future work only)

- **Columnar reachability for very many objects.** The deep scan on 100k small objects spends ~1.6 KB of
  allocation per manifest and is the whole cost of verify there (raw/costmap-many.txt). A columnar manifest
  summary would scale with metadata bytes. This is shared reachability code that GC, stats and inspect also use
  (DF92/93), so it belongs to a reachability-owner batch, not to verification.
- **Remote-aware freshness re-read.** With a remote cache smaller than the offloaded bytes, the whole pass fetches
  every byte twice (hist: 122 MB for 61 MB of packs). A new proof contract could prove the second read from a
  per-pass digest of the remote object (an ETag/range checksum) instead. That is a protocol change, and it weakens
  what "re-read" means, so it needs a format/threat decision first.
