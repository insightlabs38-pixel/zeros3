# Method

## Pin, toolchain and binaries

Source pin DF48 close `3ab035dd` (`zeros3.go` sha256 `2c18b77d…`), the latest closed, qualified development
milestone at claim and at close (DF49 active throughout; research/next tip 41bd40c9 at 08:51Z). The host had
Go 1.24.7; the go command auto-downloaded the go1.27.0 toolchain module at 07:43Z to satisfy go.mod, and
every engine binary and test run here used go1.27.0. Arm A `zeros3-df48` (built with -trimpath, clean);
arms B and C `zeros3-f22p` = pin + `patches/F22-P1-*.diff`, built in a disposable detached worktree (no
-trimpath); the exploratory arm A2 rebuilt the pin without -trimpath. Digests: `raw/holdout/IDENTITY.txt`,
`raw/latency/IDENTITY.txt`. Harness binaries are rebuilt from `code/iobench` and `code/barrier` (Go 1.24
modules, stdlib only); their digests matched the binaries used (checked 08:43Z).

## Host and counters

Firecracker VM, 4 vCPU, 15 GiB, kernel 6.18.44, ext4 (data=ordered, `rw,relatime,discard`) on virtio
`/dev/vda` with a write-back cache. Unprivileged throughout: no cache drops, no remounts, no device-mapper.

- Process: `/proc/<engine pid>/io` (rchar/wchar are page-cache traffic; read_bytes/write_bytes are block
  I/O the process caused, write_bytes at page granularity) and rusage CPU.
- Block layer: `/proc/diskstats` for vda (writes, sectors written, flushes, write and flush ms). This is
  the guest block layer: it includes ext4's journal, never device-internal or NAND amplification.
- Allocation: st_blocks x 512 and st_size over the store, by file class.
- Windows: each phase starts after an unmetered syncfs of the store's filesystem, so earlier writeback is
  not charged to it; after the workload an explicit `drain-syncfs` phase is metered and charged
  (bytes/PUT = put + drain). Process stop and store close are recorded separately and not charged.
- OS-cold reads use posix_fadvise(DONTNEED) on the store's files only (never a global cache drop). The
  engine's startup segment scan re-warms the active segment, so tiny GETs could not be made process-cold
  and OS-cold separately (NOT RUN as a separate lane).
- Attribution: strace (`-ff -ttt -y -s 0`, file, descriptor and sync syscalls) in separate, smaller,
  instrumented lanes; `code/parse_strace.py` classes syscalls by store path. Instrumented lanes inflate
  latency (tiny PUT p50 0.748 to 1.613 ms; tiny GET 0.23 to 1.211 ms) and change group sizes, so ratios
  and decisions use uninstrumented lanes only (F22-014).

## Lanes

- Screening (`code/screen.sh`): 1 KiB at 1 and 16 writers, duplicate content at 16, mixed 4 KiB-4 MiB text
  at 4, 64 MiB at 1, churn (64 KiB x 6 versions, 20% deletes); each uninstrumented and instrumented.
- Reads (`code/lanes2.sh`): 2,000 x 1 KiB plus 60 mixed 4 KiB-16 MiB text objects; whole and 4 KiB /
  64 KiB / 1 MiB ranges, warm and OS-cold, 1 and 16 readers, plus instrumented passes.
- Maintenance (`code/lanes3.sh`): 300 keys x 6 versions x 64 KiB text, 5% edits, 25% deletes; then
  `versions prune -keep-last 1 -apply`, `gc -apply`, `repack -apply`, `compact`, and a verifying GET pass;
  plain and instrumented passes on copies of one pristine store.
- Barrier control (`code/barrier`): the engine's small-PUT syscall pattern out of the engine (segment
  record pwrite, segment barrier, journal frame pwrite, journal barrier, 512 B ack slot), with variants
  that remove size changes, pre-zero, combine files or replace a barrier with sync_file_range. Pre-zeroing
  and allocation are metered as `setup` and reported both excluded and charged.
- Matched comparison (`code/abrun.sh`): arms A, B, C; one writer and 16; three reps in rotated order;
  each put verifies every acknowledged object by SHA-256, and a separate get process re-reads them after
  a restart. Dev corpora: synthetic 1 KiB rand and Go 1.27.0 `src/runtime`; holdout frozen in HOLDOUT.md.
- Exploratory after the holdout (`code/latrun.sh`, labelled as such everywhere): 8,000 x 1 KiB at one
  writer, 5 rotated reps, arms A, A2, B, C, to localize H5.

## Evaluation

`code/holdout_eval.py`, committed with the dev results before the holdout ran, implements HOLDOUT.md's
metrics and rules exactly (medians of three reps; flushes over the same put + drain window; L3 record size =
A/L1 segment bytes per PUT, 9,037 B). The frozen H7 definition excludes setup bytes; BARRIERS.md also
reports whole cost.

## Qualification of P1 (`code/run-tests.sh`)

193 selected tests (segment, journal, recovery, crash, multipart, maintenance, DF37/38/40, FB03, P3, B4,
F22) with presize on and with `ZEROS3_SEG_PRESIZE=off`: PASS (116.8 s and 116.4 s); race on the concurrent
segment selection: PASS; vet: PASS; standalone build: PASS (`raw/tests/qual2.txt`). New tests
(`raw/tests/f22-tests.txt`): 7 PASS, 1 SKIP (the kill helper runs only as a subprocess). The first
qualification (`raw/tests/qual.txt`) FAILED `TestFB03_SegmentDedupAgainstLooseChunks` because P1 then
re-presized re-adopted segments; that was removed. `TestP1C_RecoveryCutsTornTailsAndKeepsAcknowledgedRecords`
then failed because it read the open segment's st_size as its valid prefix; the test was adapted
(`patches/F22-P1-test-model-p1c.diff`, owner review) and passes in both modes. Full root suite, root-qualify,
authority lanes and fuzz: NOT RUN. Power-loss replay: NOT RUN (privileged).

## Harness incidents

strace-wrapped servers detached on SIGTERM to the wrapper and survived screening lanes (up to 6 idle);
an aborted maintenance step in lanes2 left two idle servers from 08:19 to 08:40Z (during lanes3 and the
qualification). Idle background measured at 14 writes and 120 sectors per 10 s with no flushes. The harness
now signals the engine first, and abrun.sh records and stops any stray engine; none was found in dev,
holdout or exploratory lanes.
