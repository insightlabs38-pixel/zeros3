# MA3174 · Release estimate-only programs before the second warm pass

MA3169 showed all 31 Three.js targets followed long rankings. The first
warm pass retained 248 verification programs (1,684,866 capacity slots),
not the short-ranking trials that MA3148 tried to pack. The second pass
made 248 nonzero-locality trials, already compacted by the incumbent.
Select a different candidate rather than repeat the unexercised test.

Keep every scalar width/estimate and keep the first-pass program for
every independently predicted single. Drop only unused long-ranking
programs before building second-pass trials, not the selected programs
or target bytes unconditionally. Require a known prediction, no union
fallback in this initial test, and preserve a correct rematch path if
the eventual plan chooses an unexpected single. Report explicitly
released descriptor capacity separately from actual sampled Go memory
and allocations. Use the same authentic SHA-512-checked Three.js slice,
three fresh cold arms (stock, trim, same-stock), 384 MiB Go target and
identical applied output and reported write totals. This is not
production WAN, RSS or general optimizer performance.
