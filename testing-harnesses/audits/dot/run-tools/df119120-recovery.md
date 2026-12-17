# DF119/120 native recovery
Read STATE.md and the exact audit/dot ref before acting. The
immutable owner manifest is `owner-df119120/manifest.json`.
If needed, recover the source with `restore-pinned-root.py`.
Neither the owner branch nor any other working branch is writable.

Do not duplicate a live native run. The current explicitly named
tail is MA4600, MA4602, MA4604, MA4606, MA4608, MA4610, MA4612,
MA4614, MA4616, MA4618, MA4620, MA4622, MA4624, MA4626, MA4628, MA4630, MA4632, MA4634, MA4636, MA4638, MA4640, MA4642, MA4644, MA4646, MA4648, MA4650, MA4652, MA4654, MA4656, MA4658, MA4660, MA4662, MA4664, MA4666, MA4670, MA4672, MA4674 and MA4676.
Read STATE.md for newer receipt links before choosing the remaining subset.
Check for later checkpoints before using this list. Verify the
exact owner and both locks; verify existing phase receipts and
run.exit markers before queuing only unfinished work with
`bash run-tools/resume-df119120-audit.sh maNNNN ...`. Do not rerun
a complete input phase because a later independent stage failed.
If a prerequisite is blocked, other ready lanes can continue.
Only the verified GitHub connector writes audit/dot. Preserve
private analysis and local generated inputs during any attach gap.

An optional read-only view is
`python3 run-tools/inspect-checked-phases.py --require focus,race maNNNN`
for stages with those labels (use the actual labels for each gate).
It checks the pinned engine and receipt log digests and reports
incomplete or missing evidence, not elapsed runtime or replayed tests.
The phase runner still checks each original input fingerprint when
resuming, and a compiler phase requires its exact executable or a
recovery of the verified artifact. Do not infer a pass from a log alone.

MA4610/MA4612 initially failed before compiling: Go's self-embed rejects
an irregular (symlinked) zeros3.go. The corrected lab drivers materialize
and hash-verify that file only; test source and other pinned inputs
remain unchanged. Their original failed phase attempts are not receipts.

For cloud detach, `inspect-hosted-phases.js` can check already published
receipts entirely through the connector, with no filesystem or Node
runtime required. Load the script from its immutable audit/dot commit,
evaluate `inspectHosted({commit,stage,phases,owner,engine,fetchText})`
and make `fetchText(path,commit)` return exact connector text at that
commit. A missing or incomplete connector response is not a pass. The
script matches the owner manifest, checks log SHA-256 and rejects empty
go-test selection. It cannot verify local artifacts, discover unpublished
progress, reproduce a phase, or check all source blobs against the host.
It was independently exercised on published MA4618 (five core receipt
pairs); native resumption still checks and requires the real inputs.

The allowed serial launcher first checks each selected run script's
syntax and own completion-guard reference. MA4628 was corrected to
check MA4628 instead of inheriting MA4604's early return. This lint
is not a substitute for examining exact phase receipts.

The launcher preflight also rejects an ext4 guard without a preceding
producer for the same mount report. MA4636's first startup did not
reach a Go test because of that stale copied check; only MA4636 was
requeued after correction.

The launcher preflight also checks that literal patch output names
match the checksum footer. MA4662's two runtime and build phases
were not repeated: exact logs, binaries, and forward/inverse were
checked while repairing only that receipt footer.
