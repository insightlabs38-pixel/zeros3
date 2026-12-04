# MA14 reproduction

Use Go 1.27.0 linux/amd64, Bash, Python 3 and a clone with DF32's tested SHA. These commands use a local scratch store and do not publish any engine changes.

    bash code/run.sh /path/to/repo /path/to/go /tmp/ma14-ab
    bash code/service.sh /path/to/go /tmp/ma14-ab
    bash code/flat.sh /path/to/go /tmp/ma14-ab
    bash code/integration.sh /path/to/repo /path/to/go /tmp/ma14-root

The first command regenerates the six diffs, applies each independently, checks native output parity and runs five alternating A/B pairs. The second compares full signed list handling with synthetic but valid bounded-upload state in an initialized store, not HTTP networking, filesystem listing or actual upload throughput. The final command tests the same original/selected root subset; set MA14_PICK_FLAT=1 to choose the bounded flat alternative on the pinned branch. Patch artifacts are independent unless explicitly described otherwise.
