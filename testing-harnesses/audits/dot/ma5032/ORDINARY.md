# MA5032 ordinary: real wide retirement preserves old readers

One clean DF123/124 producer. In an actual ext4 store with 4,160 packs,
maintenance logically retired 64 independent packs with the wide
selection path. A held reader could still read its deleted object
through the old locator, and every one of the 64 files still existed.
After that reader drained, the next pass unlinked all 64 with no
replacement writes. Reopening deep-verified the 4,096 survivors;
a spread of 241 signed reads matched exactly, and a signed deleted-key
request returned Not Found.

Five ordinary groups passed, including the two preexisting process
crash-cut groups and isolated corruption handling. Small-case
selection remains stock, as does selection with fewer than 32 actual
uncanceled entries. No lock moved and no observed real pass timing
claim from this evidence. Race, two retire-all groups, both Linux
builds and the exact patch/inverse remain to qualify.
