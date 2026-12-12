# MA2309: index timing repeats with bounded batch widths
Separate a normal Finish path from one that explicitly drains the async body writer before timing. Compare 128/512/1,024-entry CRC batches with two stock labels. Ten rotated five-arm repetitions per four sizes/formats and two writer states: all 400 whole pack digests and independently verified index rows matched, including across the drained control.

- The previous V2 regression did not recur: for 128 rows per block, cold-normal large V2 CPU ratios were .671/.972; drained V2 ratios .731/.832. Large V1 was .935/.842 normal and .937/1.030 drained. These results do not establish a universal speedup, but argue against a large consistent V2 regression. Smaller timings and A/A were noisy.
- For 16,384 rows, stock Finish allocated 852,504 bytes versus 7,320 / 27,800 / 57,880 at 128 / 512 / 1,024 rows per block. 1,024 total rows kept near-stock timing at 128 rows per block, with 57,880→7,320 bytes. Larger batches do not justify additional workspace.
- Retain the incumbent path on small packs; qualify only the 128-row batch at a conservative 1,024-entry threshold. Do not move production flush timing based on this test.

Run bash ma2309/run.sh and use run-tools/summarize-paired.py with grouping lane,drained, stocks 0,4 and candidates 1/2/3. Concatenating native.part-00 through native.part-02 recovers the complete raw receipt.
