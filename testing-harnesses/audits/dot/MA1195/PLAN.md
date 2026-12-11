# MA1195: qualify bounded serial staging-proof workspace

Keep the already qualified copy reuse and attach payload/decode/reader
scratch only to the same serial CLI applied batch. Strict 1.5 MiB
retention cap; generic callers and callback behavior unchanged. No
removed checks, no sync refactor, no cross-pack retention after return.
Test raw and compressed native moves and already-moved retry, callback
early return, large/small reuse, and the original crash/adoption gates
under normal/race. Supply exact standalone and MA1181-add-on artifacts
with unchanged producer keys; no automatic merge or combination claim.
