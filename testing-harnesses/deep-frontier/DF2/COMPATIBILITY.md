# Confirmation refusal and supplemental holdout

The frozen zlib run failed before publication for every GF7 lane. The first failing proposal was a valid dynamic block in zlib 1.2.13. It spans 2,320,458 DEFLATE bits at phase five, with 288,592 tokens, a 296,815 B dense packet and 290,058 B of exact compressed bytes. Both packet forms exceed the reader's 256 KiB limit, even though the decoded frame fits the separate 4 Mibit span limit. The incumbent compiler selected the dense proposal by compressed price alone. No malformed authority was committed. This is a compiler eligibility bug shared by DF1 GF7 and DF2's first compiler, rather than a failure of arithmetic correction replay.

Preserve the original [first confirmation evidence](results/confirmation-frozen.jsonl) and the refusal. Qualify a compiler that obeys the existing length fences, splits oversized raw frames at verified byte cuts, and attempts a valid sparse packet before abandoning an otherwise legal large frame. Keep GNU Make as an independent result for the earlier freeze. Treat zlib as a compatibility diagnostic for any revised compiler. Run independent confirmation of the revised compiler on the pinned CommonMark cmark tag archives below. No cmark program or storage measurements have been made.

| Release | Compressed SHA-256 |
| --- | --- |
| cmark-0.30.2.tar.gz | 6c7d2bcaea1433d977d8fed0b55b71c9d045a7cdf616e3cd2dce9007da753db3 |
| cmark-0.30.3.tar.gz | 85e9fb515531cc2c9ae176d693f9871774830cf1f323a6758fb187a5148d7b16 |
| cmark-0.31.0.tar.gz | bbcb8f8c03b5af33fcfcf11a74e9499f20a9043200b8552f78a6e8ba76e04d11 |
| cmark-0.31.1.tar.gz | 3da93db5469c30588cfeb283d9d62edfc6ded9eb0edc10a4f5bbfb7d722ea802 |

Get each archive from `https://codeload.github.com/commonmark/cmark/tar.gz/refs/tags/<tag>`. The code and policy must be committed before opening these native performance results. Preserve the original archive, GF2, CDC, adjacent GF7 and oldest GF7 baselines and the full retention states.

The narrowed compiler policy checks the existing reader cap before accepting dense frames. Literal fallbacks larger than the cap are split on byte boundaries and hashed per output slice. Within the original DEFLATE frame span limit, the relative candidate may recover an oversized block when its sparse packet can be proved exact and beats the split raw payload including its record and target metadata costs. This preserves the reader's old bounds and keeps the original policy for ordinary input frames. The test with an independently constructed 300 KiB fixed block exercises both paths.
