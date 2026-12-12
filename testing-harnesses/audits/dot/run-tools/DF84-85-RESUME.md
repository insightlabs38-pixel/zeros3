# Resume DF84/85 work without replaying finished phases

Start from the [handoff](../DF84-85-AUDIT-HANDOFF.md) and use `restore-pinned-root.py` with `df84-85-root-manifest.json` to verify the immutable source. Compare the current audit ref to the last verified receipt before writing anything. Reuse the actual successful logs and phase markers, not an inferred success flag. Failed or interrupted attempt logs are diagnostic only.

For new native scripts that use disposable build output, source both `run_phase.sh` and `run_build_phase.sh`. Set `AUDIT_INPUT_KEY` to cover source, Go version/toolchain, fixtures and relevant flags, and set `AUDIT_BUILD_TMP` to a fresh directory. Run `audit_linux_build_phase amd64 log` or `audit_linux_build_phase arm64 log`. A verified build pass can be reused after moving the output directory; this is not an artifact export. Existing phase names/keys are left untouched so in-flight receipts stay valid. Run the shell-only `test_build_phase_resume.sh` to check that a relocated directory skips the proven check and changed architecture or engine needs another check. That helper test uses a mocked compiler; the actual Go build receipts are in their own MA reports.

## Recover the active audit files in a new root

The checkpoint manifest names an immutable audit commit and a Git blob identity for each rule/test source and completed stage marker it restores. Materializing these files does not run a test, invoke Go, or write a Git ref. Keep a later result if its receipt is already verified; do not overwrite it with an older checkpoint.

```sh
toolroot="$PWD"
python3 "$toolroot/run-tools/restore-audit-checkpoint.py" "$toolroot/run-tools/df84-85-audit-checkpoint.json" NEW_WORK_ROOT
cd NEW_WORK_ROOT
python3 run-tools/restore-pinned-root.py run-tools/df84-85-root-manifest.json recovery-df84-85-1e83878
bash "$toolroot/run-tools/fetch-df84-85-fixtures.sh" lr621/corpus
```

The pinned fixture helper downloads the original nginx and Zstandard release archives and verifies the recorded SHA-256 before installation. If their files are present it checks rather than overwrites them. Bring the Go 1.27 toolchain required by the runners and create each selected stage's `src`, `tmp`, and `raw` directories before running it.

The MA2398/MA2402 runners reuse the already verified MA2394 experimental **generated source**, not its completed benchmark process. If that source directory alone disappeared, reconstruct it deterministically:

```sh
base="$PWD/recovery-df84-85-1e83878"
mkdir -p ma2394/src ma2394/tmp
cp "$base/zeros3.go" ma2394/src/
for f in "$base"/{go.mod,*_test.go}; do ln -s "$f" ma2394/src/; done
python3 ma2394/generate.py ma2394/src/zeros3.go
python3 ma2389/generate-test.py ma2382/ma2382_test.go ma2394/tmp/ma2389_test.go
gofmt -w ma2394/tmp/ma2389_test.go
python3 ma2394/generate-test.py ma2394/tmp/ma2389_test.go ma2394/src/ma2394_test.go
cp ma2394/slot_test.go ma2394/src/
gofmt -w ma2394/src/{zeros3,ma2394_test,slot_test}.go
test "$(git hash-object ma2394/src/zeros3.go)" = e6faac2fd76cfd06024f51c99c9079028db7259b
```

Similarly, `python3 ma2390/generate-test.py ma2381/ma2381_test.go ma2390/src/ma2390_test.go` recovers the earlier input for MA2395 without rerunning MA2390. Phase markers are exact, and old files differing from those pinned cause the helper to refuse replacement.


Verified from a fresh temporary directory: all 51 audit artifacts installed directly from the immutable GitHub revision and a second pass verified the existing files. A deliberate local mismatch was refused without replacing the file. The two exact public release archives were separately fetched to a new directory and verified on a second pass. Completed Go experiments were not replayed during this recovery check.

## Later multipart checkpoint

Apply `df84-85-multipart-checkpoint.json` with the same restore helper to recover the later multipart runners, test sources, the two pristine standalone patches and their completed gate receipts. It is anchored at the immutable audit commit recorded inside it. The 42-file extension and the earlier 51-file checkpoint share five entries with identical blob identities; applying both to a new root does not overwrite any file. Do not replace a newer qualified receipt in an existing work root. Independently verified installation and re-verification from the exact local audit source copies; no Go tests ran during this later exercise.
