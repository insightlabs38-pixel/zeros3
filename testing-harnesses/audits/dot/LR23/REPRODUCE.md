# Reproduce LR23

Use Linux amd64, Go 1.27.0, Git, bash, taskset, curl and Python 3. Copy the LR23 audit folder to scratch and use an unmodified DF37 source file from `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`. Keep MA33's published audit folder available; it supplies the native test sink, original release fixture builder, and paired summary code. Download the MA33 bridge releases using its pinning script; they are not the LR23 confirmation assets.

    bash code/build.sh /path/to/DF37/zeros3.go /path/to/MA33
    bash code/screen.sh raw /path/to/MA33-dev-fixtures
    python3 /path/to/MA33/code/summarize.py raw lane >raw/screen.tsv
    bash code/acquire.sh fixtures/holdout
    bash code/confirm.sh raw "$PWD/fixtures/holdout"
    python3 /path/to/MA33/code/summarize.py raw hold-encode >raw/hold-encode.tsv
    python3 /path/to/MA33/code/summarize.py raw hold-replay >raw/hold-replay.tsv

The development runner explicitly uses the already-studied Lua, curl and nginx bridge releases (curl only in the trace), and controlled random, structured and periodic inputs. Vendor release and input identities are in the published MA33 and LR23 receipts. The independent GNU archive files are original gzip bytes verified with release announcements, not reconstructed distributions. They remain in disposable local scratch, not Git. Production test checkouts, format flags and storage paths are unchanged.

`raw/parity-stock.tsv` is the full canonical candidate/budget and native content identity receipt. Matching alternative receipts verified byte equality before summarizing hashes. Native held-out receipts hash output units with boundary lengths, stored skeleton, range-index data, independently inflated plaintext and original gzip file. `raw/*-all.log` benchmark tapes concatenate individual runs with a filename marker; split at the marker to run the summary script. No timing claims come from the instrumented trace, nor do these tests simulate media I/O or attacker traffic.

The secondary diagnostic is a separate source-only instrumentation pass, never used for timings. Generate it from `variants/trace/zeros3.go` using `python3 code/trace_frontier.py …`, then build the instrumented file with MA33's `primitives_test.go`, `native_test.go`, and LR23's `trace_frontier_test.go`; run `TestLR23FrontierTrace` on the development assets at one worker. Its numbers record which candidate paths ran, not how long they took.
