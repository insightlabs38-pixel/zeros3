#!/usr/bin/env bash
# build165.sh PINTREE: lab binaries into $W/bin: *-base from a worktree of the pin, *-new from this one, the shaper and the policy
# simulator. The pin's micro test needs its own get/put (the old signature): replace the three helper lines at the end.
set -eu; W=${W:-/tmp/w165}; H=$(cd "$(dirname "$0")" && pwd); R=$(cd "$H/../../../.." && pwd); mkdir -p $W/bin
for t in "$1 base" "$R new"; do set -- $t; cp $H/zeros3_df165lab_test.go.txt $1/zeros3_df165lab_test.go
  (cd $1; go build -o $W/bin/z-$2 zeros3.go; go test -c -tags df165lab -o $W/bin/lab-$2 .; rm zeros3_df165lab_test.go); done
(cd $H/../../DF80/code/netproxy && go build -o $W/bin/netproxy .); (cd $H/sim && go build -o $W/bin/sim .)
