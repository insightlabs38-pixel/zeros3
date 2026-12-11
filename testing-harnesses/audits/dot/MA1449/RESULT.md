# MA1449: sparse cold training on naturally compressed input

Stage real gzip archive bytes plus two uncompressed source members into one ordinary cold pack. In the gzip-jq mixed lane, the production early check reached COVER with a 49,857-byte training sample and an 85,036-byte dictionary target. All 15 staged packs verified and were byte-identical. The guarded sparse trainer lowered median allocation from 39.2 to 23.5 MB and median whole staging wall time from 76.4 to 47.3 ms; all five paired runs improved both.

The curl cohort did not reach COVER at all: the stock early preview contained no eligible input in its bounded positions. The combined harness intentionally reports that missing coverage as a failed assertion, while the jq subtest passed independently. The curl result is a bypass control, not evidence of savings or a failed pack verify. This makes a deployment frequency study more valuable than adding an unconditional sparse table.
