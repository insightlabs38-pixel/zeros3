# LR956 / LR958: actual namespace discovery costs vs sketch pricing

[Sources and test design](PLAN.md). Instrument the existing native
projection comparison with independent peer counters. Exact edits
matched the independent oracle throughout normal and race; inherit
the independent FB16 randomized/signed passes on the unchanged
engine. The corrected measurement includes application framing
and expected MAC length, not HTTP transport or elapsed time.

| In-place updates, 65,536 keys | Native discovery, lexical | Native discovery, same hash-leaf area | Hypothetical sketch |
|---|---:|---:|---:|
| 1 | 1,166 B | 1,150 B | 264 B |
| 16 | 6,326 B | 1,310 B | 4,224 B |
| 128 | 35,648 B | 3,380 B | 33,792 B |
| 1,024 | 179,122 B | 22,112 B | 270,336 B |

Equal cached roots cost 314 total application bytes and one round
with no discovery; all nonempty sample plans took eight rounds.
The hypothetical 1.5×/44-byte-cell pricing can beat tiny dispersed
diffs on discovery bytes, not the hash-clustered controls beyond
one edit, or the largest ordinary control. Lexical locality does
not survive keyed hash placement. A cold sketch would inspect
131,072 memberships in this fixture; a warm one needs maintained
state. No sketch decoding, proof, HTTP latency or lifetime cost
was measured. Preserve current exact reconciliation and reserve a
sketch experiment for measured long-RTT distributed sparse edits.
