# Reproduce LR112

Go 1.27. Assemble MA172 plus MA173 and MA174 (preview SHA-256
0f642ea13a19e5c37bbd199e1a2c17b37c436676e6b815fb7f4a9e68e8f75ed0).
Prepare pinned LR110 releases and set LR110_CORPUS. Add
code/panel_test.go and LR108's put_test.go. Run TestLR112MetadataPricing
on pinned P2/P4. P2 used panel.first.go.fixture before gzip controls.
P4 adds actual whole-stream gzip and verifies exact replay.
Race repeats jq-tree, jq-gzip and litestream-tree. Concatenate raw
split chunks per panel, then run code/summarize.py on the results.
