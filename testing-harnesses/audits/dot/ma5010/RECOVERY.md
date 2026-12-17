Both signed ordinary follow-ups already passed under the validated
stock binary. The race command exited before creating its executable;
the receipt log had no diagnostic bytes. No race tests ran and no engine
failure is inferred. Keep and reuse the exact normal binary and results.
Retry only race after sufficient verified scratch recovery.

A second race compile also produced no native executable or diagnostic.
Retry uses the exact same two intended race tests and TestMain, with
temporary registration aliases only for never-selected and unreferenced
test entry functions. No selected test body, init or helper changes;
the transformation proves its exact inverse and the native executable
must list both intended groups. The old normal owner and results are
retained verbatim. This qualified scope is not an unfiltered race run.
