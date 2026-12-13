# MA2736: isolate the raw-pricing holdout

For the rejected serial raw-pricing lane, compare the same diagnostic
binary with original and blocked seeded sampling, original and finalized
carry batching, and a fixed-stack offset list for <=64 records. Two
placebo labels run the same code. Full pass apply on the original
24-record source packs plus a 144-record holdout with comparable input
bytes; check all retained bytes and exact output pack/report digests.
AB order is balanced across six cyclic Williams rows. Keep the same
5% CPU / 8% elapsed and five-of-six loss gate for diagnosis. Diagnostic
flags are never proposed for production; binary-parity attribution alone
does not reverse MA2732's deployed-binary gate.
