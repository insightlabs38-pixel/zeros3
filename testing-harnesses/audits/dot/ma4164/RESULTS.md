# MA4164: sparse head size wins survive moving dispatch out of the index loop

Ten genuine cURL/nginx Zstd fixtures exact in ordinary and race, with
short, multi-block, long, concatenated and explicit/no-model controls.
4 rotated normal rounds. Candidate mode 79 (bounded ring/history plus
sparse heads and coarse dispatch) vs 71 (only the bounded ring/history
and coarse dispatch) allocates:

| Replay geometry | cURL | nginx |
|---|---:|---:|
| tiny | 16.82→0.11 MB | 16.84→0.13 MB |
| short | 17.77→3.09 MB | 17.88→3.20 MB |
| multi | 20.71→12.32 MB | 20.63→12.24 MB |
| concat | 83.24→68.56 MB | 80.97→66.29 MB |
| long | unchanged | unchanged |

Moving dispatch alone does not change these allocation classes. Timing
varies across dense and sparse controls: no independent dispatch speed
claim. Don't promote unbounded probing. [MA4178](../ma4178/PLAN.md) tests
one-way dense fallback with fixed probe caps and genuine forced-fallback
controls before considering a clean sparse-head patch.
