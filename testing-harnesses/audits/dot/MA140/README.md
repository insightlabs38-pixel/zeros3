# MA140: smaller windows for real adaptive online maintenance

**EFFECTIVE for the scoped foreground/maintenance mix; select row16 only.** Base: preferred MA139 source SHA-256 `8bb5f6ce63dfe293ef13cd05474c2cf1597a2c2ebc1a0658856372c10b4bef1f` on closed DF44. Result: `b6ece14806f4285509554761d3cff3afc4bf99eea1cd47c735f3fc01c7440d9e`. No engine source on the publication branch changed.

Existing adaptive background yielding governs when staged work can start its next unit, but cannot interrupt an already launched preparation window. Limit it from 64 to 16 records only when that existing option and an actual pacing checkpoint are present. Keep the 8 MiB size guard, serial cutover, offline and fixed policies, order, source/retirement budgets, pack proof, and configured duty behavior.

**Real online maintenance:** 78 paired-condition trials with exact pack IDs, byte-identical live objects, verified foreground writes and deep store checks. With the existing 55% duty target, SQLite mixed foreground p99 fell **28.84 → 11.52 ms**, while paired maintenance wall was **1.091×**. Go-binary mixed p99 fell **55.26 → 16.60 ms**, maintenance **1.061×**. The first actual replacement record arrived roughly 2.6–2.8× sooner in every adaptive pressure condition. The SQLite mixed zero-duty initial baseline contained large host stalls; the extreme improvement there is not a reliable capacity estimate.

**Fresh affinity controls, 40 trials:** 4-core mixed and 2-core steady adaptive tails improved again at near-original wall time. The one-worker serial fallback and the unpaced path retain original geometry; their timing moved around between acquisitions without evidence of a consistent regression. See raw/quiet-summary.tsv. Figures are local host observations, not production p99 or guarantees under remote reads.

**Unselected alternative:** add a 2 MiB limit to the same 16 rows. It yields at 10 rows in the 192 KiB test and gives identical packs, but no repeatable added advantage on the real corpora. Keep it separate for workloads with large, expensive records.

Both candidates passed existing online maintenance, old-reader lease, concurrent writer, recovery/crash and signed CLI tests. Selected row16 also passed repeated mixed-online/race, exact geometry/cancellation, vet and a standalone stdlib build. No new config flag or default policy. See PRIMARY.md, METHOD.md and QUALIFICATION.md.
