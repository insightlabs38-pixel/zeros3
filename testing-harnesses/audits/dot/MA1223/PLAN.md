# MA1223: transfer serial tier verifier scratch to recall only

The current recall already streams 4 MiB scan windows, so changing
the io.Copy buffer is not the first candidate. Isolate its per-pack
local verification workspace instead, borrowing the previously
qualified MA1195 proof only for this serial recall. Compare raw
4/24-pack scopes, bundled and independent, with four alternating
pairs. Preserve exact staged local pack bytes, sync/rename/retirement,
signed reads, Verify, and measured origin bytes. No new recall network
or layout policy. Test compressed selection separately if warranted.
