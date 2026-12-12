# Rehydrate the DF82/83 remote-read research

Use this after a workspace restore, not to recreate completed test receipts. Fetch this script and the checkpoint manifest from the audit branch. Ensure Git, curl, Python 3 and the pinned Go 1.27 toolchain are present.

```sh
python3 run-tools/recover-remote.py NEW_WORK_ROOT run-tools/remote-recovery-20261212.json
cd NEW_WORK_ROOT
bash ma2328/fetch-fixtures.sh
```

You can supply `--base-archive` to reuse the exact downloaded baseline archive; each root file is still checked against the pinned Git tree. The manifest fixes the audit commit and independent Git blob hashes of the scripts. Existing files with different contents are refused rather than overwritten. Do not use a mutable branch as a substitute for the immutable manifest revision.

The helper does not run Go tests or change any Git ref. Restore only to a new or matching directory. Read the [remote handoff](../DF82-83-REMOTE-HANDOFF.md) and published receipts, then start only genuinely unfinished stages. Scripts that require a prior qualification also require its receipt or a replay of the relevant prerequisite check; never manufacture a success flag.

Verified against a fresh temporary work root: 350 pinned source files and 43 audit files restored, with no test or ref writes. The qualification bench processes were not rerun during this check.
