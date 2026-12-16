# MA4144: independent complete-frame recall for short-frame sizing

Use official zstd 1.5.7, archive-byte pinned public cURL and nginx tar
prefixes, and actual benchmark-produced frames at 4 KiB, 96 KiB,
384 KiB and 3 MiB. Writer advertises a 4 MiB window without content
size. Verify plaintext via CLI separately before storing the receipt.
Exercise short and multiple actual model-coded blocks, explicit-no-model
controls, the no-change >1 MiB path and concatenated short+long frames,
including generic readers that cannot donate known buffer size.
Compare per-factor allocation and exact compressed output on all
frames, ordinary/race. These are full replay controls, not restart,
stock SST publication, physical storage or latency assertions.
