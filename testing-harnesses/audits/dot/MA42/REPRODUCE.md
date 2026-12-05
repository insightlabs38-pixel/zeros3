# MA42 reproduction

Linux, pinned Docker-equivalent or cloud scratch, Go 1.27.0, Git 2.56.1, Python 3, GNU tar and patch. Recreate `variants/stock` with only go.mod and zeros3.go from DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`. Match raw/scope.sha256. Copy the MA42 code directory into scratch. Make `fixtures-clean`, `tmp` and `raw` there, then run:

    python3 code/fixtures.py /path/to/zeros3-repo a87a40f288f58495b4ec8049522ff31cd2fb4d43 fixtures-clean

Verify SHA-256 values against raw/corpus-clean.txt. Use `MA42_FIXTURES=/absolute/scratch/fixtures-clean`, `GOMAXPROCS=3`, and a local `TMPDIR`. No actual user store, service, bucket or external traffic is needed. Do not run benchmarks concurrently.

For exact original screen reproduction, use `code/screen-audit.go.txt` as variants/stock/audit_test.go and the original generator `code/variants.initial.py.txt` as code/variants.py for the screen only. Build stock with `go test -c -o stock.test` from variants/stock; run its `TestMA42Exact` into raw/stock-exact.log; then run screen.sh and `python3 code/summary.py raw screen stock`. Native callback compatibility was added after the isolated screen; the selected composition patch includes it.

Restore current variants.py for the remainder. Run the header and leaves screens as documented in their scripts. The leaves screen layers its alternatives on variants/ingest/zeros3.go, not the raw stock. Header-only patch layers on variants/ahead. Keep the additional concurrent/duplicate-piece tests in the composed test package. The retention test is paired stock and selected pool control; raw/pool preserves all samples.

For full compatibility, write the composed source from patches/selected-from-df39.patch directly onto a clean DF39 scratch checkout. Overlay code/audit_test.go, extra_test.go, retention_test.go and signed_git_test.go. Run selected commands from code/qualify.sh and signed-gate.sh (or run the listed Go tests from scratch). Compare the exact source SHA and do not confuse the isolated allocation results with the signed test's timings.
