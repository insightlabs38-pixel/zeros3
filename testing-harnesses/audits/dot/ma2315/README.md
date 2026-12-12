# MA2315: whole-repack interactions for finalization and verify changes
Use the actual offline repack with the three test switches for large index batching (1,024 record cutoff), verified index CRC reuse, and lazy full-verifier buffers. MA2310's separate segment-tail patch is not part of this test: these inputs are already sealed. Include a real partially dead raw pack reclaimed with the verified-raw path and three compressed stores. All 72 output pack SHA lists, codec counts and sizes matched, and sampled objects reopened exactly.

| Store | Allocated bytes vs stocks | CPU vs stocks | Wall vs stocks |
|---|---:|---:|---:|
| Small JSON preset | .970 / .975 | 1.175 / 1.137 | 1.158 / 1.130 |
| Raw reclaim incl. verified staged proof | .991 / .990 | .915 / .939 | .927 / .924 |
| JSON + nginx windows | .932 / .929 | .924 / .993 | .928 / 1.017 |
| JSON + curl windows | .930 / .937 | .957 / 1.058 | .988 / 1.071 |

The mixed stores allocated 6–7% less with inconclusive timing. Raw reclaim retained its verified proof and improved measured time modestly. The combined small preset path shows a CPU and wall warning not visible in the component-focused probes; do not recommend a blanket combination based on reduced allocation. The next test isolates emission and full-verifier buffer decisions in small and mixed compressed stores. Run bash ma2315/run.sh.
