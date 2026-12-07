# Reproduce

Needs: a Linux host with ext4 under the store paths, Go (the repo's go.mod pulls go1.27.0), strace for the
instrumented lanes, Python 3. Nothing privileged; nothing downloaded beyond the Go toolchain module.
Paths below use `/home/user/bin` and `/home/user/runs`; change them in the scripts if needed.

```
# 1. Binaries (from a clone that has audit/df-f7-f14 and the DF48 close)
git worktree add --detach /home/user/src48 3ab035dd3ea4498716bac3b1bdce51359120dfa5
(cd /home/user/src48 && go build -trimpath -o /home/user/bin/zeros3-df48 .)
git worktree add --detach /home/user/wt-f22p 3ab035dd3ea4498716bac3b1bdce51359120dfa5
cd /home/user/wt-f22p
for d in presized-segments tests test-model-p1c; do git apply <F22>/patches/F22-P1-$d.diff; done
go build -o /home/user/bin/zeros3-f22p .
(cd <F22>/code/iobench && go build -o /home/user/bin/iobench .)
(cd <F22>/code/barrier && go build -o /home/user/bin/barrier .)

# 2. Qualification of P1
bash <F22>/code/run-tests.sh            # selection in both modes, race, vet, build; ends TESTS-DONE

# 3. Screening, reads, maintenance (DF48)
bash <F22>/code/screen.sh /home/user/bin/zeros3-df48 OUT
bash <F22>/code/lanes2.sh /home/user/bin/zeros3-df48 OUT
bash <F22>/code/lanes3.sh /home/user/bin/zeros3-df48 OUT df48
python3 <F22>/code/summarize.py OUT/put.jsonl
python3 <F22>/code/parse_strace.py STRACE_DIR PREFIX      # syscall attribution by store path

# 4. Barrier control (bytes/commit, flushes, p50 per mode)
for m in cur segfa falloc prezero prezero-srf combined combined-prezero; do
  /home/user/bin/barrier -mode $m -rec 1450 -frame 132 -label r1 >> OUT/barrier.jsonl; done

# 5. Matched comparison and holdout (corpus lists: see below)
bash <F22>/code/abrun.sh dev-synth synthetic OUT 3
bash <F22>/code/abrun.sh dev-runtime LIST_RUNTIME OUT 3
bash <F22>/code/abrun.sh holdout LIST_HOLDOUT OUT 3
REC=$(python3 <F22>/code/holdout_eval.py OUT/ab-holdout.jsonl holdout --rec-only)
#   L3: 3 rotated reps of cur, prezero-srf, combined-prezero with -rec $REC -frame 132 -n 1698
python3 <F22>/code/holdout_eval.py OUT/ab-holdout.jsonl holdout --barrier OUT/barrier-l3.jsonl

# 6. Exploratory latency follow-up (after the holdout)
bash <F22>/code/latrun.sh OUT 5 8000
python3 <F22>/code/amplification.py AMPLIFICATION.tsv RECEIPTS.jsonl...
```

Corpus lists (not published): every regular file under the go1.27.0 toolchain module's `src/crypto` and
`src/net` smaller than 1 MiB, sorted by path (holdout, 1,698 files, list digest `f1096a50…`), and the same for
`src/runtime` (dev, 1,203 files, `b9ffb919…`). `find $M/src/crypto $M/src/net -type f -size -1048576c | sort` with
`M=/root/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64` reproduces the holdout list digest
(verified at close; the digest covers absolute paths, so use the same module path); `-size -1M` would select
nothing. Check both digests in HOLDOUT.md before use.

Expected: block-layer numbers depend on filesystem, mount options and device cache mode; compare arms on
one host, never absolute numbers across hosts.
