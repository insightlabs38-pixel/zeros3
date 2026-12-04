# Reproduce MA23

    bash lab/reproduce.sh /path/to/zeros3 /path/to/go1.27.0/bin/go /tmp/ma23

Linux amd64, Bash, Python 3 and Go 1.27.0, a clone containing the exact tested DF32 commit, and a writable scratch directory. All signed transfers use ephemeral local endpoints and actual native CAS. There are no downloaded corpus or service credentials needed. The preserved patch is against the tested engine, not the root working tree of audit/dot.

The script checks source identity, regenerates the compared source and copies with no extra runtime dependencies, reruns the combined screen and isolation matrix, applies the selected stack with git apply, builds it standalone, and reruns normal and carry-over checks. The first compile corrected omitted synthetic-source arguments only in the benchmark. The scratch optimization respects the exact callback lifetime. No compiled binary is checked in.

The GC attribution uses a fixed 36 signed relays after priming and a collection, repeated in fresh processes. The sole reason to run the additional GOGC=off cells is to distinguish GC feedback from representation or syscall costs; it is not a deployment recommendation or a whole-application tuning result. The largest control can temporarily allocate about 110 MB before GC. See raw/fixed.tsv for individual measurements.
