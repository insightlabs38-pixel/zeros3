# MA3960: namespace projection sparse hash levels
The signed projection cache retains up to two scope trees. The
fixed hash levels alone allocate 2,236,960 bytes per tree, even if
empty. Preserve the same 16-way hash tree, hash partition and wire
format, but index only populated small hash nodes initially (≤128
rows), and go dense before committing >128 distinct leaves. No
promotion on dry-run; large initial trees stay dense.
Compare exact branch payload for short and full digests, invariants
during absence/deletion/growth, signed replication and normal/race.
Measure allocation and elapsed on empty/small/boundary/dense paths.
No authorization, MAC, wire, scope, token or key-placement change.
