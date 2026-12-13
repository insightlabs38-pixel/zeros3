# MA2510: regenerate and verify release metadata on the combined preview

The active b51a46e7 integration remains separate from research/next. Start with the exact MA2508 code-only candidate that passed actual interaction checks. Use the reviewed pinned project source-map generator; build an unmodified pinned baseline's producer updater and use it only on the local candidate. Verify that only generated regions changed, check the producer's actual compiled source identity, and compile Linux amd64 and arm64. This is a complete portable preview artifact, not upstream readiness or a whole-suite claim. When the owner publishes a different engine or root test set, rebase and revalidate against that exact source. No protected branch writes.

Result: sealed engine blob fd703424bb90b740a0d44b75da40b7fbad931b24.
The unified patch applies without fuzz and recreates the exact sealed source.
Only the source map and source stamp changed during regeneration; existing
producer closure digests remained unchanged. Compiled producer identity
and both Linux cross-builds passed.
