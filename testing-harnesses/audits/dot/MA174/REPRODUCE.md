# Reproduce MA174

Go 1.27. Start with exact MA173 preview SHA-256
a8373c5b58a466026a102e8665dbe6d888741636cfd2d93726fbff116dd2e769.
Apply patches/preview-encoder.patch or generate with code/gen.py BASE.
Expected SHA-256 0f642ea13a19e5c37bbd199e1a2c17b37c436676e6b815fb7f4a9e68e8f75ed0.
Use code/gen.py BASE experiment | gofmt for the matched full exporter
panel, code/panel_test.go and LR108's put_test.go in a minimal module.
Set LR110_CORPUS to the digest-checked acquisition. Mode 0 dense new,
1 dense reused, 2 uniform sampled, 3 size-guarded sampled/reused.
Run TestMA174NativeEncoderAblation pinned P2/P4 and summarize logs
with code/summarize.py.

For final-code fresh imports add MA173 code/roundtrip_test.go and
fence_test.go (with the same minimal wrapper) to the uninstrumented
preview. Set MA173_OLD to the MA172 comparator. Run TestMA173
and repeat cmark-tar, jq-tar and litestream-tree with -race.
