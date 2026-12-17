# DF121/122 audit recovery

Inspect the exact audit/dot ref and STATE first. Only audit/dot is writable.
DF121/122 owner `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94` is pinned
by its exact 393-file manifest. Restore via `restore-pinned-root.py` if
needed; materialize only the self-embedded engine for Go. The DF119/120
tail keeps its own pin and existing successful receipts.

Check the outer and inner native locks before launching. If no other
stage owns the runner, invoke the published MA4680–MA4718 (even-numbered qualified or queued stages)
launchers only for work not already verified. They serialize using both
locks. Inspect an exact success first:

```sh
python3 run-tools/inspect-checked-phases.py --owner owner-df121122 \
  --require-run-pin --require owner-focus,owner-race ma4680 ma4682
python3 run-tools/inspect-checked-phases.py --owner owner-df121122 \
  --require-run-pin --require native ma4684
```

The launcher pin screen detects accidental cross-owner attribution;
it does not replay a phase or authenticate an untrusted runner. The marker
still binds the phase input and exact log; the phase runner recomputes
its fingerprint before reuse. Do not mark a logged but failed/empty
attempt complete. Reconstruct scripts and completed receipts via the
connector; during a disconnect, continue hosted/source/literature work.

For a connector-only check, use the immutable published
`run-tools/inspect-hosted-phases.js` with
`ownerPath: "owner-df121122"`, the exact owner and engine, and a pinned
publication SHA for all reads. DF121/122 requires its published
stage success marker. This only authenticates the recorded evidence;
it cannot recover a missing executable or run a test.

Use `bash run-tools/resume-df121122-audit.sh maNNNN ...` with the
specific remaining stage names. Its controller lock detects an existing
native queue even between stages; each stage still takes both native locks.
If a successful marker conflicts with exact receipt verification, it is
held for inspection rather than rerun. Independent ready stages continue
past another stage's failure.
