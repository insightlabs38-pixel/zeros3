# Reproduce LR136
Restore selected MA208 (../RECENT_DF45.md), copy code/budget_test.go.txt
to *_test.go alongside pinned Go module and root store_test.go, then
build lr136.test using go test -c. Run code/run.sh in a disposable ext4
directory (its ./ext4 child is the test destination). It builds one
published V4 fixture for each format, clones the fixture per workload
and applies exactly the same input by seed across policy arms.
Taskset affinity is 2,3; change to disjoint available cores as needed.
After primary panel, code/holdout.sh runs the longer J2 cases at 8192
updates with the same verified seed data and a different random stream.

Open times are warmed shared store reconstructions in one process, not device cache
or power-failure measurements. Each epoch uses the median of three native
opens. Average those medians over equally weighted sampled epochs for
the stated expected restart cost. Checkpoint bytes are total final
generation file sizes produced by explicit publications (not syscall
bytes or physical write amplification); timed separately from mutation.
Rebuild/output noise is visible in raw logs and a second seed. Use
python3 code/summarize.py raw to regenerate summary.tsv.
