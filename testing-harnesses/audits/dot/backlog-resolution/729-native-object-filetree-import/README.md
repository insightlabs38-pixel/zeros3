# Native local object-to-file-tree import (unit 729)

Independent patch against owner source `9f1ee3c455c44a45d05fc2e859ab72f67ccd1bf4` (engine blob `24ce0cc20ce24b858abfdddd02d7885196651f6f`), not against any other Dot patch. The final patch includes regenerated producer identities. The preidentity excerpt is development evidence only.

The offline `tree object-import RECIPE.json|-` command and Go API resolve existing object/version or named snapshot entries once, validate the request and source identities, then publish one new native FileTree root or generation. Existing paths are not replaced. Example recipe:

```json
{"import_version":1,"entries":[{"path":"src/example.txt","source":{"bucket":"source-bucket","key":"example.txt"},"mode":420}]}
```

The optional `tree` and `expect` fields select an existing tree and require its expected head generation. Source fields are the existing ComposeSource object or snapshot fields. Each entry can additionally specify flat SHA-256 and mtime. The returned source receipts identify the actual versions, ETags, sizes and verified full SHA values. Failure before commit discards the staged destination generation. Cancellation is checked before starting atomic commit; it does not interrupt the existing atomic publication protocol mid-commit.

For ordinary complete physical chunk lists, verifies each CAS chunk and computes the full original flat hash, then publishes direct native immutable extent rows. There is no new representation, on-disk format, dependency, network endpoint or remote materialization. Paged, inline, empty and non-physical sources use the existing verified ordinary reader/writer path. Existing FileTree→object composition already exists; this complements it rather than duplicating it.

## Reproduction

Apply only `native.patch` with `patch --fuzz=0 -p1` to the exact owner engine; compare the recorded engine SHA and Git blob. Copy the Go test files to the same directory. Set `ZEROS3_BACKLOG_729_ROOT` to the parent containing `ext94/treeA`, `ext94/treeB`, and the exact included manifests `ext94/filesA.tsv`, `ext94/filesB.tsv`. The original fixture acquisition script identifies the pinned source revisions and builds; no external filesystem image is required for this test. The ordinary suite also accepts the lifecycle and paged controls without the real source fixtures when selected individually. Run:
```sh
go test -v zeros3.go zeros3_backlog_*test.go -run '^(TestBacklogNativeObjectTree729|TestBacklogObjectTreeLifecycle729|TestBacklogObjectTreeLifecycle729Paged|TestDF45ProducerIdentity)$'
go test -race -v zeros3.go zeros3_backlog_*test.go -run '^(TestBacklogNativeObjectTree729|TestBacklogObjectTreeLifecycle729|TestBacklogObjectTreeLifecycle729Paged)$'
```

The archived runner captures exact local build commands and individual receipts. Wall times are one balanced-by-fixture but ordered local measurement, not a general service throughput claim. Directory creation timestamps are not fixed in this native API, so across stock and native implementations compare file hashes/counts and individual metadata, not entire tree digests across different wall-clock instants. Each resulting tree's own visible digest is stable after collection and reopen.

## Result
Unit 729 ACCEPTED independent native patch #165 (81 published; 84 individually preserved pending publication). Exact DF163 owner engine 24ce0cc20ce24b858abfdddd02d7885196651f6f; final blob dd2c6e31e7700514ccf69b1cad46b590fa157199, SHA-256 f811e503ee1b97fac9b7782e09fcf4e54f6ad21832bc4c8459ca6ef68b0ee373.

Native local atomic object/snapshot-to-FileTree import and offline recipe command. Resolve versions once using existing compose source contract; verify physical CAS records with scoped pack scratch and compute actual full source SHA; directly use the existing immutable FileTree extent grammar. Existing destination paths are refused; new root/generation publishes only after every entry succeeds. Paged/inline/empty/unavailable physical lists go through the existing verified streaming writer. No new transport, representation, authority mode or proof weakening. The API complements existing native FileTree→object composition.

Native normal actual A670/B538 complete file families: A60,686,229 bytes, mapped60,685,702 and copied527; allocation326.38→5.67 MB (-98.26%), local wall1.166→0.291s, allocated store delta106,496 B in both arms. B60,721,861 bytes, mapped60,721,145 and copied716; allocation319.37→5.11 MB (-98.40%), local wall0.891→0.128s, disk94,208→90,112 B. Every original file SHA and native structural check/deep passed before and after source deletion, full history prune, collection leaving only the destination root, and reopen. The native tree's own digest remains exact across its lifecycle; directory timestamps differ between independent stock/candidate arms and are not claimed identical across arms. Prior reference unit728 separately normalized metadata and verified same stock/direct tree digest.

Normal and race lifecycle independently qualified old/current object versions, exact snapshot entries, ETag and flat SHA conditions, normalized destination paths, inline and empty objects, CLI stdin, mode/mtime, duplicate paths, stale conditions, wrong SHA, invalid path, cancellation without publishing, existing generation append and old generation retention. Additional actual 129 MiB paged source (512 paged rows and 4 tail rows) streamed fallback, complete 135,266,304-byte exact SHA and deep PASS in normal and race. Native build, producer guard, zero-fuzz replay, primary normal/race and paged normal/race exit 0. No whole-campaign composite or full retire-all gate claimed. This is a reusable independent patch for the eventual consolidation, not a change to owner or already-published branch head.
