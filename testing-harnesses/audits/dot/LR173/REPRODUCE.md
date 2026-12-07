Base source: selected MA296 on closed DF47, zeros3.go SHA-256 2437f6fe4c4af0fa127c5fdbd07dbffa8f799b6502a2cce57d9e621a34d46b86. Apply observation-only.patch to an isolated native test overlay and copy code/lr173_trace_test.go. Go 1.27, GOMAXPROCS=2 on CPUs 5,6, GOFLAGS='-p=1 -buildvcs=false', GOGC=73, local ext4. Native DF22/DF38 fixture tests provide the signed loopback source.

    go test -v -count=1 -run '^TestLR173NativeTrace$' .
    python code/replay_pages.py raw/native-trace.log

Trace records contain only generated fixture ordinal, range geometry, bytes and cache eligibility. All selected objects/ranges are checked exactly. Simulation compares an 8 MiB GET run cap at equal page-cache size, starts empty per fixture panel, and assumes sequential coalescing of contiguous misses. It does not model production cache file format/durability, dynamic read-ahead or provider latency.
