# DF119/120 native recovery
Read STATE.md and the exact audit/dot ref before acting. The
immutable owner manifest is `owner-df119120/manifest.json`.
If needed, recover the source with `restore-pinned-root.py`.
Neither the owner branch nor any other working branch is writable.

Do not duplicate a live native run. The current explicitly named
tail is MA4600, MA4602, MA4604, MA4606, MA4608, MA4610, MA4612,
MA4614, MA4616, MA4618, MA4620, MA4622, MA4624 and MA4626.
Read STATE.md for newer receipt links before choosing the remaining subset.
Check for later checkpoints before using this list. Verify the
exact owner and both locks; verify existing phase receipts and
run.exit markers before queuing only unfinished work with
`bash run-tools/resume-df119120-audit.sh maNNNN ...`. Do not rerun
a complete input phase because a later independent stage failed.
If a prerequisite is blocked, other ready lanes can continue.
Only the verified GitHub connector writes audit/dot. Preserve
private analysis and local generated inputs during any attach gap.
