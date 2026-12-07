# MA362: Run only one whole-chunk fallback after an unserved span

The manifest reader previously called a helper that attempted an authenticated partial read and then performed a whole-chunk fallback. The caller discarded that fallback and invoked its own whole-chunk path. Let the manifest reader try only the authenticated partial read and use its existing whole-chunk path once. Other callers of the shared helper keep its existing return contract. Range bounds, block proof, whole digest proof, retirement checks, and error reporting remain on their respective paths.

On a native fixture with old-format offloaded blocked records and no remote read index, four exact 2 KiB partial responses required eight successful whole-record proofs on stock and four on the patch. This compares proofs, not GET count or wall time: remote page caching can mask duplicate work on the network. Existing native raw, blocked, LZRC and fallback tests also passed. No full-suite or race claim for this unit.

Apply selected.patch after MA356 (raw 1f8ddd905ff332a281cd3b6067759afdbe93d1e145364b7291577207cdd00daa). Output ea96a5ca7a41182fc1a6cb9fc9a630659312f90cde981d39fb6520f6bcdfe9fe. Apply the MA355 repository test migration and add code/ma362_fallback_test.go. Run TestMA362OffloadedSpanFallback and TestDF23RemoteSpan/NativeRemoteSpans; set MA362_EXPECT to stock or selected for the paired run.
