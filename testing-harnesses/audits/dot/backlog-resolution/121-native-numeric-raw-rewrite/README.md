# DF139-I1: offline raw rewrite threshold, actual numeric values
Independent unmodified DF139 (8c8941471b643db3f833a6246fb3f0795041c396, engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c). Unit120 established codec11 gains for exact raw decoded numeric arrays; this pass uses full native ordinary ingest, close, physical store accounting, explicit offline repack at three existing RawMinBenefit policies, reopen and verified complete and 64 randomized range reads. All three held-out scientific arrays are from unit108; no new container semantics.

| Actual heldout | Raw allocated B | 25% threshold | 10% threshold | 5% threshold |
|---|---:|---:|---:|---:|
| ERSST | 4,231,168 | 1,863,680 | 1,863,680 | 1,863,680 |
| NCEP | 3,907,584 | 1,929,216 | 1,929,216 | 1,929,216 |
| RASM | 4,231,168 | 1,753,088 | 1,748,992 | 1,748,992 |

The actual ordinary ingest produces raw records (54/58/46). Existing offline default25 converts nearly all to codec11 or static. Relaxing the threshold selects one more small candidate, saves about 364–365 *logical* bytes; only RASM crosses one filesystem allocation block. The 5% policy does not improve stored size compared with 10% and takes markedly more CPU in this panel. All reopened raw values and selected ranges are bit-exact; deep native verification passes. These are actual native full-store allocations, unlike unit120's pack/recipe comparison.

Resolution: do not lower the default globally on this evidence. The intended mixed 10–25% benefit / read-heat workload is not represented by these highly compressible arrays. Keep the specific heat-aware pricing proposal open for an actual marginal-grain corpus, and reuse user-controlled policy where useful. Raw ingest versus rewrite storage improvement is large, but native DF139 already implements it. No new patch, no cumulative work.
