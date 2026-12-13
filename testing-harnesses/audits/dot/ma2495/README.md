# MA2495: confirm DF87 READY source identity without repeating tests

DF87 published READY at 364c29e3c5531a8e3f3446e6f33613aeeba7f4a7 and released its lease; it names aed75446f559868c236f6da3f61268a4dad61b6a as the candidate. Compared GitHub root trees at those two commits and the cbc3466 audit input. All 364 root blobs are byte-identical, including zeros3.go and zeros3_df87_test.go. The differing trees are documentation/receipts/state, not a new engine. The machine-readable paths and Git blob SHA list are in root-source-pins.json.

The independent native receipts already on audit/dot therefore apply to this same DF87 engine and root test set, not to a merged DF86–DF87 engine. Re-run affected qualification only on new combined source. No rerun merely for a docs-only checkpoint, and no writes to either owner branch or research/next.
