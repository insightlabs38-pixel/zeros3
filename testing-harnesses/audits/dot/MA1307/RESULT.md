# MA1307: qualify canonical prune UUID validation without formatting

Adds one selection check to the exact [MA1299](../MA1299/RESULT.md)
engine. The cumulative DF69/70 patch or the MA1299 add-on rebuilds
engine SHA-256
`3da38b51e23ce7ee3a907d1a6ab5b1f86ffcf6a20918a16339ae35ff03d92304`
at zero fuzz, with unchanged producer keys. Use one form.

The prune parser uses the namespace's existing canonical reader
instead of round-tripping each valid UUID through its output string.
Accepted lowercase dashed IDs and rejection of ordinary alternate
forms match the old path, with unchanged JSON framing and journal
semantics. [MA1305](../MA1305/RESULT.md) isolates the allocation gain;
the qualification repeats the exact old/new parse comparison.

Six targeted normal and six race groups passed, including batched
prune/apply/replay, snapshot and restored-root retention, producer
and crash-journal checks. Both Linux architecture builds passed.
This is a narrow parser patch, not a durable-apply speed claim.
