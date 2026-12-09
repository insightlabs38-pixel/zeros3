# MA711: mixed signed delete retry ordering (prevalidated design)

Closed DF61. Compare MA707 orphan-recovery-only source against MA708 unsealed shared-release diagnostic. In each repeat use an actual charged reserve (normal or abandoned staging) and inject journal ENOSPC only while it exists. Park an independent signed single DELETE and signed three-key DeleteObjects after their first ENOSPC and release the chosen winner all the way through response before letting the other take recovery. Both release orders. Check every returned key, status, exact reopened object state and native deep verify. Stock criterion: only first handler succeeds. Epoch criterion: both recover. This plan is source-only until result receipts are published.

Generate separate test sources by running instrument.py against exact MA707 source and against clean MA708 (not the prior already instrumented source). Compile sequentially, no full suite. Set MA711_EPOCH=1 only for the candidate.
