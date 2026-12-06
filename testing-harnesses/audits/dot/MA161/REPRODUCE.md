# Reproduce MA161
Use Go 1.27 on the detached closed DF44 checkout. Follow ../RECENT_DF44.md
through MA160; copy that file as `base.go` outside the checkout.
Apply this batch's selected patch to a copy `selected.go`.
Set `A` to this batch directory and use two scratch Go module copies of the
DF44 checkout, one for qualification, one for the same-binary comparison.

In the qualification checkout, copy selected.go to zeros3.go. Copy
code/{rows,fixture,error}_test.go into the checkout. Build the three control
functions with `{ echo 'package main'; echo 'import ("bytes"; "encoding/binary")';
for m in base last batch; do python3 "$A/code/gen.py" /path/base.go "$m" study; done; } >modes.go`.
Run go test with the test patterns in TESTING.md and go vet/build zeros3.go.

In the paired checkout, generate zeros3.go with
`python3 "$A/code/pairgen.py" /path/base.go /path/selected.go >zeros3.go`.
Copy fixture_test.go, error_test.go, proof_time_test.go and
paired_open_test.go.fixture (as open_test.go). Build with `go test -c` then
run TestMA161WholeProof at GOMAXPROCS 2 and 4 pinned to distinct pairs/quads.
Use MA159_STORE pointing to a fresh path and MA159_OPEN_N=4200 (required
environment variable) with TestMA159PrepareOpen, then run TestMA159WarmOpen at P2.
The boolean is false for baseline, true for selected. Sequential groups
of two are paired; reported time ratios are median within-pair ratios.
