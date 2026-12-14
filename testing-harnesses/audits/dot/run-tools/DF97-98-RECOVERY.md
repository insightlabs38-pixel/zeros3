# DF97/98 rollback recovery

The cloud workspace rolled back to an older snapshot while the audit
branch and verified receipts remained intact. The recovery replay
materialized 555 files from immutable commits and an extra six fixture
inputs. All bytes were checked with Git's blob hash. The exact engine
and both independent qualified patches were reconstructed and seven
recorded stage marks restored from authenticated pass/build receipts.
Do not infer a pass from a missing local run marker or an unfinished log.

Starting in the isolated audit worktree and with the same cloud
toolchain and producer fixture, use:

```sh
python3 run-tools/recover-df9798.py
bash run-tools/hydrate-df9798.sh
bash run-tools/resume-df9798-current.sh --status
bash run-tools/resume-df9798-current.sh --run
```

The recovery manifest is an immutable bootstrap, not a branch-wide
checkout and not a feed of the latest decisions. Verify the current
GitHub branch head and lease before resuming. When the branch has advanced, fetch its queue-inputs.json,
independently verify the manifest's blob hash and include it with
`--overlay queue-inputs.json --overlay-ref <verified-commit>`.
This selects only the scoped frontier and the named runner helpers.
`--check-only` checks a local restoration without rewriting it. Preserve unfinished attempt logs and any different local
input in the recovery backup instead of treating it as a receipt.
Fetching source does not write to GitHub, and experiment commits are
still published only through the connector to `audit/dot`.

When resuming a large overlay, add `--runtime-only` to restore
commands. It omits overlay-only PLAN/README documents and
redacted receipt archives, not code, raw phase results, stage
markers or base-manifest paths. The omitted artifacts remain
available at the pinned GitHub checkpoint. The same file-count
limit and exact Git blob checks apply. Use `--check-only` in
either mode to verify without downloading or replacing files.

For the newer DF99/100 frontier, use `--latest-owner` with a
hash-verified pinned overlay, then
`bash run-tools/resume-df99100-current.sh --status` or `--run`.
That mode retains explicit cross-owner inputs, the new owner
manifest, and DF99/100 frontiers without restoring old optional
receipts or repeating already-qualified stages. The new owner
source tree is recreated by exact Git object identity if needed.
