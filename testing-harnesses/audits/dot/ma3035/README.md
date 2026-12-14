# MA3035 · Reuse exact typed reads for shared delta-base manifests

The candidate still opens and verifies every shared base
manifest and every referenced base chunk. It avoids creating
owned text digests only to reconstruct the verified binary
rows, using a private handle confined to each reader.

On native verified changes-only deltas, CPU was 0.914× shared
(6/6, A/A 1.010×), and 0.805× mostly unique (5/6, A/A 0.936×).
Allocation fell 10.5% and 20.2%, respectively, all 12 pairs.
Full-bundle negative-control allocations were unchanged and
timing varied around A/A. All 72 verifier reports matched
and actual packed full/delta restore oracles passed. This
supports the typed-base reader without changing proof
selection, import staging or transferred bytes.
