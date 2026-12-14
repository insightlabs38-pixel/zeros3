# LR842 · Shared immutable snapshot-session rows: modeled admission

Stock allows four tokens and 256 MiB of charged index data. An
alternative can share an immutable index by snapshot identity plus
the hash of the independently validated descriptor; token count,
fresh file checks, and full validation on open remain unchanged.

Across seeded 2,400-arrival scenarios based on four real archive path
geometries, sharing reduced hot same-snapshot peak charge from 20.3 to
5.9 MB at the observed path-list sizes, but did not increase admitted
sessions. At 16× widened namespaces, modeled fallback fell 851→590
for repeat restores of one snapshot but only 558→550 for spread keys.
At 24× and with changing generations, it fell 1,255→694; sharing
cannot blindly treat equal IDs as the same descriptor. These are
synthetic arrival/scale curves, not traffic, heap, or throughput
measurements. Keep shared sessions as a pressure-specific research
candidate, not an implementation commitment.

Reproduce: `python3 lr842/session-model.py lr839/raw/rank.json`.
