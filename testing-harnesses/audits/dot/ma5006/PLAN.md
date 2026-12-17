# MA5006: compiler-free pristine CLI small-merge holdout

Reuse the SHA-checked archived stock DF123/124 executable from MA4798,
not its candidate. Seed real signed writes and close/reopen each segment;
recompress with one source while stopped so the later trials isolate small
merge. Exercise signed manual maintenance epochs at count caps one and
eight with the same starting store, read all bodies after reopening, and
count actual pack files and allocated ext4 blocks separately from reported
writer bytes. If either warmup geometry or clear-cap experiment fails,
record the evidence; no repair/engine patch or default policy from this test.
