# Resume only the DF103 audit frontier

Fetch `run-tools/recover-df9798.py`, its spec and the queue
manifest from the same verified immutable audit/dot reference.
Run that recoverer with the existing `--overlay` and
`--overlay-ref` arguments plus `--df103-only`. It restores the
DF103 runtime files and the exact cross-owner dependencies needed
for their tests, including the source map and phase runner.
The narrower 32-file runtime profile passed a local hash check
at this checkpoint; the DF103 native root is hydrated separately.

Then run `bash run-tools/resume-df103-current.sh --run --df103`. The native
stage lock and successful phase fingerprints still apply.
Do not use this mode to recover the old DF99/100 measurement queue.
For that, use `--latest-owner` and its separate launcher.

Use `--status` on the launcher after reattaching. The launcher
runs the remaining independent stages even when one test fails
or exits without a valid completion marker. It returns nonzero
at the end if anything is unfinished; do not bypass attested
source acquisition if that shared prerequisite fails.

Before a long native gate finishes, register intact test-phase
pairs listed by `python3 run-tools/ready-phase-receipts.py maNNNN`.
The runner reuses a restored log only when its digest and input
fingerprint still match. A partial attempt never qualifies.

The latest launcher also verifies the pinned Linux/amd64 Go
1.27.0 compiler before running tests. If the audit's toolchain
directory is empty, it downloads and verifies the official
archive before installing atomically. A different existing
compiler is not overwritten.

If the combined profile reaches its manifest cap, recover the
owners separately. Use `--df99100-only` with the same attested
overlay for the historical work, then run
`bash run-tools/resume-df99100-current.sh --run` if it is still
needed. Use `--df103-only` for the historical DF103 owner. `--plan-only`
prints the rotated profile size without any downloads.

The tracked DF99/100 coordinator has now exited successfully:
all 33 stage markers match the durable inputs (see
`recovery-pack-audit/df99100-closed.json`). Do not resume it
during ordinary DF103 recovery. Its split profile remains
available for independent historical reproduction.

The `--df103-only` profile ends before MA3382; it does not bootstrap
the later DF104/105 owner. Use the separate integrated profile below.
The newer owner verifier reuses exact old bytes and fetches changed
compiled files from the immutable closure. Do not apply older sealed
patches to the new owner and claim identical qualification.

For a new clean gate, the default still uses its full selected
suite in both normal and race. An explicit new stage may omit
the purely static producer-identity group from race by setting
both AUDIT_RACE_TARGETS and AUDIT_EXPECT_RACE_GROUPS while keeping
that group in ordinary and the existing exact stamp guard.
Keep all runtime/signed/recovery tests in race. Report the actual
counts; do not weaken or relabel a historical gate. MA3392's
static check alone took 24.76 s under race in its receipt.

For the live DF104/105 audit, use `--df104105-only` at the same
pinned recovery overlay, followed by
`bash run-tools/resume-df103-current.sh --status --df104105` or
`--run --df104105`. This keeps only the integrated owner runtime
queue and exact shared helpers. The status action never hydrates
or runs tests. The run action rehydrates the exact derived owner
source when missing even if its earlier native qualification
marker already passed. Historical investigation still uses the
older profiles explicitly.
