# MA1194: use spare prefetch capacity without displacing the peer

MA1192 falsified all-or-nothing oversized admission for a prefix revisit.
Compare stock, reject-all oversize, first available slots, and a fixed
head/tail split within the same estimated free charge. Keep ordinary
demand, disk hits, RAM prefetch and proof exactly as before. Replay
the peer/prefix/tail and repeated phases on the same checked archives.
Use an independent corpus if a policy looks promising. The snapshot
does not reserve capacity across concurrent fills; do not call it a
hard guard or a default before concurrency and physical-cap validation.
