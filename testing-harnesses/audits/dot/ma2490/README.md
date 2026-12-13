# MA2490: authentic compressed-record-heavy Verify holdout

MA2476 showed less than 0.4% whole allocation change where only about 28 KB of compressed input actually reused. Re-run the same worker-owned scratch mechanism on exact active cbc3466 with two complete unmodified published curl source tar streams, comparing default packs and native recompressed packs. Within each physical layout require exact full Verify reports with A/A controls and measure the actual compressed stored bytes that did not need a fresh input buffer. This tests the missing activation case; keep ordinary serving, raw and native-dictionary record lifetimes unchanged. No default or upstream edits.

## Result
All 24 full reports matched. The normal physical layout reused no input and total allocation stayed around 107.27 MB. On the recompressed two-release store, the candidate reused 9.37 MB of stored input per run and whole allocation declined from 129.69–129.71 to 119.65 MB (about 7.7%). Wall medians 118.4 vs 120.6/120.8 ms are too close for a speed claim. This stronger holdout justifies testing the clean worker scratch separately (MA2493), not applying it to all codec paths.
