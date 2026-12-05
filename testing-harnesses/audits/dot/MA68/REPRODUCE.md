# MA68 reproducibility
Use Linux amd64, Go 1.27.0, Python 3 and a local scratch checkout that contains DF39. The source and scope hashes in raw/scope.sha256 are checked at setup. Fixtures generate isolated stores. Experiment probes are inserted only into copied tests' engines. The uninstrumented patch files apply directly to DF39.

    bash code/reproduce.sh /path/to/zeros3 native
    MA68_CPUS=2,5 bash code/reproduce.sh /path/to/zeros3 bench
    bash code/reproduce.sh /path/to/zeros3 qualify
    bash code/reproduce.sh /path/to/zeros3 race

For the historical refusal test, run the ordinary compiled root test from a repository with historical commit 1e261c299e52478f736ba88b803c53eed8298489 available, using GOFLAGS="-p=1 -buildvcs=false" if the historical source is in a scratch repository with no checked-out commit. The source was fetched read-only by exact hash. The test checked that the prior executable rejected stats, verify, GC and repack without mutating the test store.

Compiler GC tuning and chosen CPUs are infrastructure controls. The tail meter counts bytes through the actual suffix/prefix ReadAll, not disk device traffic. Capacity width is only the retained active-row extent, not all store heap. For compaction, force GC at the same selection boundary on both variants and compare to the nearest pre-compaction snapshot.
