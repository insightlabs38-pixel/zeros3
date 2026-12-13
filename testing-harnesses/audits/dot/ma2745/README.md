# MA2745: retain only the deciding bytes while rewriting groups

Twelve balanced full native record-group compactions, plus four
separate GC-normalized heap samples before append. The candidate
reuses a full-victim read buffer and copies each earlier victim's
selected frames into a compact allocation before reusing it.
Validation, tomb decisions, write order and final files are exact.

| Older-retention fixture | Stock → compact allocated | Pre-append heap delta | Paired wall / CPU |
|---|---:|---:|---:|
| 10% controls, 21 groups | 18.10 → 6.10 MB | 5.87 → 1.07 MB | 0.597 / 0.546 |
| 62% controls, 20 groups | 29.68 → 20.82 MB | 5.65 → 3.61 MB | 0.649 / 0.678 |

Allocation improved in all 12 timed pairs. Sparse elapsed/CPU
improved in six of six and dense in five of six. The heap column
is one separate forced-GC sample per arm/fixture, not a timed
path or whole-process peak. Report and final group SHA matched;
all 4,608 current records or retirements were checked after reopen
in every run. Prepare a standalone patch with real B9 suites.
