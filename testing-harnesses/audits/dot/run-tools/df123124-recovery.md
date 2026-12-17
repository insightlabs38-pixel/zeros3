# Recover DF123/124 without repeating completed work

Use exact `audit/dot` ref, STATE and the 395-file
[immutable owner](../owner-df123124/README.md). Rebuild only changed
root blobs with `restore-root-delta.py`, which checks Git hashes even
for reused files. The native queue controller is
`bash run-tools/resume-df123124-audit.sh maNNNN ...`. Earlier
DF121/122 stages continue under their controller and separate pin;
both controllers use the same native locks before doing compiler work.

Read `run.exit`, current-owner phase fingerprints and real receipt
logs. A compile failure cannot invalidate an exact prior test
receipt, and a new launch must not treat a zero-byte failed attempt
as success. Check executable artifact hashes before resuming a
phase. The hosted checker validates receipt/log bytes via immutable
connector refs, not the local executables or a test replay.

A narrow compiler memory setting can be passed to the build only;
it is not a change to test coverage or cadence. If an output copy
runs out of disk, preserve the recorded input and passed lanes.
With both native locks held, the archive helper can gzip completed
focused/race binaries only after fingerprint verification. Pack
sources, build logs, patch hashes and proof receipts remain intact.
To rehydrate before an artifact reuse/check, run:

```sh
python3 run-tools/pack-completed-test-binaries.py --restore maNNNN
```

Rehydration verifies the exact decompressed SHA-256. The helper was
checked on a round trip and incorrect-hash rejection. It does not
remove failed attempts, pinned source, or user data.

For a bounded serial takeover use `--wait 1200` on the current-owner
controller; the default still rejects an already-held queue. Capacity
repair happens after compiler-cache reclamation and before large test
builds. Focused race executables can omit unused linker debug symbols
when the linker or final copy runs out of space. Race instrumentation,
test selection and all recorded ordinary receipts are unchanged.
This is not a change to the upstream qualification command.
Completed older Linux builds packed separately can be rehydrated
with `bash run-tools/restore-checked-cross-build.sh maNNNN arm64`
or `amd64`; the old cross-build receipt proves the bytes.

Use atomic replacement for launcher or controller revisions; do not
edit an inode that an active Bash process is reading. The controller
checks and runs a per-stage launcher snapshot, so later edits affect
only a later invocation. If an invocation ends after the test phases,
check all file hashes and local executable artifacts before restoring
a missing completion marker. Do not infer success from empty output.

If a Linux build completes but its copy into ext4 gets ENOSPC,
`select-cross-output.sh` lets the retry link to a regular file on
verified temporary storage. The executable-phase checker hashes
that regular file, not a symlink. A final checked link provides
the usual artifact path for the patch receipt. The choice is
saved for exact retry. Unchanged builds still use the original
path and reuse their existing fingerprints.

The same regular alternate-output mechanism handles a test
executable's final ext4 copy failure. `select-test-output.sh`
records only the selected binary location; `run_executable_phase`
still fingerprints the actual file and reruns only that missing
compiler/test phase. Fingerprinted older test archives may be
linked from a verified temporary archive; restoration verifies
their decompressed bytes and fails closed if the target vanished.

## Keep storage admission intact during live signed fixtures

An isolated Go build can fill ext4 enough for the **real** ZeroS3
space floor to decline the signed seed PUTs. MA4790 race and the
first MA4792 ordinary fixture attempts met this 507 response
before any timed delete. Do not lower the store floor or treat
these attempts as timings, architecture regressions, or passing
tests. Reuse other verified lanes and retry only incomplete ones.

The audited workspace recovered headroom by packing completed
MA4772/78/86 executables and losslessly deduplicating identical
auxiliary updater copies from five old completed stages. The
archives were first checked by decompressing and verifying the
original SHA before retiring each uncompressed copy. Existing
phase logs and test coverage were preserved. Restore an updater
from its checked local archive with `restore-checked-aux.sh`;
do not assume those historical binaries are available on GitHub.

### Stable inputs for newly staged resumable phases

If a fresh launcher renames its scratch source, raw `sha256sum`
output includes the path as well as the digest and can invalidate
an unchanged lane. The CLI stage passed both build lanes on its
first successful run, so this was a workflow inspection, not a
claim that those tests had to be rerun. Future launchers can use
`hash-phase-inputs.py` with canonical labels, actual pinned
source/fixture bytes and explicit toolchain/flags/environment.
Use stable relative argv after changing into the staging directory;
run_phase still intentionally hashes actual command arguments. Don't
relax owner, matching executable, log, or enabled-coverage checks.
Do not switch the key of a stage that is already in progress.

At one point the already-built CLI compatibility harness and a
new isolated session test hit ext4's real 507 floor. With both
native locks and the serial queue lock held, trimming only the
dedicated rebuildable Go cache recovered about 989 MB; no
compiled executable receipts or fixture sources were touched.
Previously measured CLI readiness was not replayed. The wider
CLI checks reused their archived verified fixture and product
executables, and the actual filesystem admission policy stayed on.

### Recovering old generated copies without replay
For closed stamped stages, `pack-closed-engines.py maNNNN` verifies
the recorded Git blob and both patch receipts before writing a gzip
archive of the generated engine. `--restore maNNNN` recreates the exact
source on demand without a native compile. Never apply to active stages.

For older closed **experimental** stages without a stamp, the narrower
`pack-closed-experiment-sources.py` admits only an explicit older
stage range with a passing log, completion marker, and generated
source launcher. It records the Git blob, SHA-256, and raw size, then
discards only the redundant uncompressed working copy after byte
equality. `--restore maNNNN` checks the receipt before recreating it.
A real restoration matched the pre-archive Git blob; the first
250-copy batch losslessly reclaimed 820,651,615 bytes. This is an
archive test and capacity figure, not a benchmark or validation shortcut.

For already-published builds archived through
pack-df123124-closed-builds.sh, use the same tested tool with explicit
lane markers, for example:

    python3 run-tools/pack-completed-test-binaries.py --restore \
        --lane linux-amd64 --lane linux-arm64 ma4896

Then check build-patches.sha256 from the stage's raw directory as
before. The archive operation verifies the original and compressed
bytes against each phase's artifact receipt; it neither removes nor
writes phase receipts. If a path uses an alternate mount, the tool
preserves it rather than dereferencing it and removing a target. Reuse
existing successful phases; do not invoke an entire closed launcher
just to restore its binary. This capacity step holds all three locks.

The routine planner skips archive-only and alternate-symlink paths
because they offer no native bytes to reclaim. This only avoids
revalidating old archives during a capacity search; the explicit
restore and any archive/new-original retirement still verify every
byte. The fake-filesystem dispatch test covers archive-only files,
existing originals, and alternate-mount links.

Completed paced research probes are handled with the same checker and
their own probe-binary artifact receipts. For example, restore a closed
probe with:
    python3 run-tools/pack-completed-test-binaries.py --restore --lane probe lr1198
Existing raw logs (or verified numbered parts) remain unchanged, so
re-evaluating statistics does not need to restore or rerun the binary.

Under sustained ext4 pressure, the planner may also archive redundant
producer-precursor scratch inputs for already-closed MA4300–4919 stages.
These are generated files, not pristine inputs or accepted engines. The
archive retains each exact byte and an original SHA-256/Git blob receipt
tied to the unchanged accepted stamp and its log. No new stamp is made.
Restore explicitly with:
    python3 run-tools/pack-closed-stamp-precursors.py --restore maNNNN
The archive/restore test rejects altered bytes and preserves the original
on mismatch. Never apply this path to an active stage.

A real pressure pass archived 77 closed precursors, reclaiming 270,190,297
bytes. In the same pass, exact older test executables were compressed and
only the rebuildable compiler cache was trimmed. Together this left
569 MiB of ext4 capacity at the next preflight; no ZeroS3 admission
setting was changed. A real archived precursor was independently
decompressed and matched to its existing stamp pin and original digest
without a restamp or prior test re-run.

When scratch (not ext4) is tight, the planner separately preserves and
compresses older completed alternate race outputs in scratch. It verifies
their published artifact fingerprint and preserves the original on any
mismatch. Restore one with:
    python3 run-tools/pack-checked-test-scratch.py --restore maNNNN
Do not reuse a missing alternate output before restoration; a log
receipt alone is not a test-binary identity.

A real scratch pressure pass reclaimed 95,849,396 bytes from three
previously qualified alternate race executables. Their decoded SHA-256
hashes independently matched the original artifact receipts. All three
retain their original path markers and can be rehydrated on demand.

## 12:39 capacity recovery: three closed historical panels

A grouped local archive retained the six old LR908/LR912/LR915 test executables exactly. The original total was 379,994,847 bytes, the verified archive 152,511,310 bytes, for 227,483,537 bytes of net reclaimed capacity. These are fresh preservation hashes for old completed generated binaries, not new historical test receipts. Test inputs and result logs were not removed. The archive binary stays in the native workspace; its archive JSON records exact contents and proof. Run pack-closed-panel-binaries.py with --verify to check every archived member without writing its original; use --restore only when native storage comfortably holds all six. The normal/race outputs of the active MA4966, MA4970 and other in-flight stages are not part of that archive.

## Entire queue launch is immutable

Start new root queues through `bash run-tools/launch-df123124-audit.sh`.
This copies the verified controller before it waits; the controller still
snapshots each stage launcher and checks required phase receipts. To edit
live tool inputs, replace files atomically rather than truncating an open
path. Older queue copies can finish under their own pins. If a controller
itself reports malformed shell input, inspect each stage and its active lock
before launching the missing stage through the frozen controller.

The mounted scratch can report two identical tmpfs rows because the paths
are bind-mounted. The former literal type comparison then disabled alternate
pre-arming even with enough capacity. On the actual runner, the original
gate kept the ext4 output at 180/413 MiB; resolved first-match mount
reporting selected the checked alternate at 118/417 MiB using unchanged
thresholds and same-device guard. The mocked duplicate-mount gate now
covers that case. No test-store filesystem or engine admission changed.

## 13:41 capacity recovery: independent historical archives

MA2498 and MA2526 closed test outputs were preserved in two separately
verified lossless archives. Three original files occupied 184,555,608 bytes;
the checked archives occupy 88,489,770 bytes, reclaiming 96,065,838 bytes.
The archives retain SHA-256, mode and length for every original. The first
attempt to copy a combined archive lacked a safe ext4 margin and left all
originals intact; the separate archive installs succeeded under the serial
native locks. Verify or restore with the explicit history-ma2498 or
history-ma2526 archive set. These are preservation receipts, not new tests.

Keep frozen controller and stage launch snapshots on scratch; an older
controller could fail copying its own launch script when ext4 was full.
For fresh pressured compiler commands the optional receipt wrapper captures
stdout/stderr on scratch, preserves the command status, and releases only
rebuildable cache after completion before recording a diagnostic on ext4.
It exposed a real mapping-output link failure rather than falsely marking
that lane complete. New attempts can strip normal executable debug symbols;
accepted phases, fixtures, and production disk guards remain unchanged.

## 14:04 scratch recovery: closed generated vendor tree

The inactive Vortex/Parquet Python vendor installation was archived
losslessly under serial native locks. Every retained source wheel
(including NumPy) independently matched the previous recorded hash.
The archive's decompressed inventory verifies path, file type, mode, byte
length and SHA of every member. Older actual fixture files and wheels
were not removed. To use the installation again, reconstruct with the
pinned-wheel restore tool, or verify the exact vendor archive first and
then restore into an absent scratch destination; never overwrite a newer
installation. No accepted Go phase or remotely stored user bundle was
removed. This changes native runner headroom, not ZeroS3 storage capacity.
