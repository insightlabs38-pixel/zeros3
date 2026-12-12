# MA2039: stable read-only verification checkpoints
A fresh disposable Go compiler scratch directory does not change
experiment inputs. Treating its random path as part of the test command
fingerprint prevented a subsequent run from reusing an otherwise
verified checkpoint.

Optional normalization covers only a compiler GOTMPDIR assignment
in the initial env wrapper, and only the named temporary directory
pattern. The real command receives the original path. Never normalize
TMPDIR, fixtures, target architecture, command args, or source
identity. The caller must bind source, fixture and toolchain digests
in its input key. The raw receipt hash is verified before reuse;
failed attempts are kept separately and never promoted.

Controls: changed build scratch reused; changed filesystem fixture
argument, source key or output did not; failure kept only a partial
log; opt-out treated both build scratch paths separately. This
reduces duplicated test work after reattachment, not the likelihood
of the cloud computer pausing. No change to ZeroS3 product code.

Run `bash checkpoint-phase-test.sh`.
