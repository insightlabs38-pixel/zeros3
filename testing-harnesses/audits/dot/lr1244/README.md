# LR1244: when preserving the stock choices matters more than filling slack

Primary full texts:
- [ByteTier, FAST ’27 prepublication, §5.3](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf):
  evaluate foreground work and background apply as separate resource
  consumers, rather than pricing both by final stored bytes.
- [D2FS, FAST ’25, §6](https://www.usenix.org/system/files/fast25-kim-juwon.pdf):
  separate logical space from physical headroom. Its device mechanism
  does not justify changing ZeroS3's actual filesystem floor.
- [HATS, FAST ’26](https://www.usenix.org/system/files/fast26-ren.pdf):
  additional compaction work competes with foreground demand; even a
  feasible extra admission is not free.

`node lr1244/model.mjs` covers 3,456 deterministic single-epoch cases.
Reproduce the stock order: dead first, then absolute benefit under a
count cap or benefit/source-size under a byte cap. The source cap is
followed by a cold-local staging gate. Example candidate methods:
joint rank traversal, residual-budget append to stock choices, and an
append only for one complete eligible unpinned cohort. Exact enumeration
prices the best overall subset and the best stock-preserving superset.
Only complete modeled original objects count as released; no delete
authorization is computed.

| Option vs stock | More modeled release | Same | Less | Added staging without extra release |
|---|---:|---:|---:|---:|
| Joint greedy traversal | 122 | 3,329 | 5 | 503 |
| Append individually to stock decisions | 118 | 3,338 | 0 | 498 |
| Append a complete eligible cohort only | 169 | 3,287 | 0 | 0 |

Joint backfill can displace a previously selected member; one case
loses a whole 151-unit original despite selecting just as many packs.
Preserving exact stock work prevents that modeled loss but leaves most
of the overall-oracle gap (169 of 1,859 opportunities in this panel).
A complete-only append is the stronger bounded lead, not a default
policy. It assumes a fixed single-tier staging headroom and known
protection; MA4960/LR1218 show why device identity alone cannot supply
an authoritative shared budget. Recompute real admission and retain
the existing collector's protected-root/grace gates. Check the next
actual [crossed geometry/cap holdout](../ma5034/PLAN.md) before a
same-tier shadow slack/backfill implementation.
