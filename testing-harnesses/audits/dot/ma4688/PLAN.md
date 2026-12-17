# MA4688: clean right-sized full pack verification

Gated on MA4682 success in ordinary/race. Keep the exact body hash,
headers, payload digests, callbacks, ordering and errors. Allocate
stored/decoded scratch from useful maxima in the already validated
index. Test a full 256 KiB raw record and a 256 KiB blocked logical
record together; existing DF122 carry and DF46/47 regressions run in
both modes, plus deep verify, remote proof, format disagreement and physical
layout reporting. Build both Linux targets and compare the exact inverse.
No throughput or physical write claim; raw-only seal fast path is unchanged.
