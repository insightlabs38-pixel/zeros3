# MA156 experimental screen

Use the LR93-selected source as zeros3.go in a temporary Go 1.27
module. Generate instrument.go with src/generate.py; copy ordinary
*_test.go from src. Set MA156_CORPUS to LR92 source .bin files.
Go test TestMA156Pricing, TestMA156RankControls and TestMA156Minima.
Set MA156_HOLDOUT=1 for the additional five fixture batches. The
shortlist fixture replaces rank_test.go when testing a protected
wide candidate beside the old top two estimates.
