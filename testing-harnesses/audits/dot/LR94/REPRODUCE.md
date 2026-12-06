# LR94

Use LR93 cumulative source (3ce6d5e0…fcf85), Go 1.27, and the
MA156 core study sources: instrument.go generated with MA156's
src/generate.py, then pricing_test.go, minima_test.go and rank_test.go.
Set MA156_CORPUS as in MA156. Run both receipt sets with and without
MA156_HOLDOUT=1. For fresh datasets first run acquire-extra.sh and
combine the .bin paths with the LR92 originals in a scratch corpus
directory. Use extra_pricing_test.go.fixture in place of the
pricing_test.go and set MA156_HOLDOUT=1. The file is a test fixture,
not production code. Check raw/extra-sha256.txt.

Add the LR94 *_test.go files and generate anchors.go from
src/anchorsgen.py. Run TestLR94PriceMatrix, TestLR94PhysicalTrials,
and TestLR94OneStage separately. Replay with policy.py, variance.py
and static.py on the three matrix receipts. src/summarize.py rebuilds
the table from the three one-stage logs. Use two pinned CPUs for
comparative timing and avoid concurrent measurement on those CPUs.

The native preview patch is separate from the cumulative source.
To rebuild from code, pass the baseline and gofmt-produced anchors.go
to previewgen.py, then gofmt. Run the native suites listed in
TESTING.md. Do not apply this preview as a preferred patch.
