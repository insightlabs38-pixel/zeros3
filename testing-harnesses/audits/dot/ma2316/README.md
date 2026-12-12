# MA2316: whole-repack ablation favors separate adoption
Two stock labels, lazy verifier scratch alone, bounded index emission alone, and the combined finalization group (also including CRC reuse). Eight rotated five-arm repetitions on small JSON and JSON+cURL release windows. All 80 actual output pack SHA lists, codec counts and sizes matched; 4,760 sampled reopened bodies matched byte-for-byte.

| Store / treatment | Allocated bytes vs two stocks | Process CPU vs stocks |
|---|---:|---:|
| Small / scratch | .981 / .981 | 1.080 / .919 |
| Small / index | .994 / .995 | .970 / .878 |
| Small / combined | .975 / .975 | 1.067 / 1.050 |
| Mixed / scratch | .934 / .934 | 1.007 / .975 |
| Mixed / index | .997 / .994 | 1.038 / .986 |
| Mixed / combined | .927 / .924 | 1.040 / .980 |

The prior 14–17% combined small CPU penalty attenuated to 5–7%, with A/A itself about 10% apart, so no reliable magnitude or speed claim. The index-only small control was directionally better than both stocks in six of eight pairs. On mixed repack, the scratch change accounted for most of the allocated-byte gain. Retain qualified patches separately; there is no validated blanket speedup or additive benefit from a bundle. Run bash ma2316/run.sh with MA2303/2307/2311 prerequisites.
