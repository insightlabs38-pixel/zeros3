# MA2911 · Standalone qualification of typed reclaim scratch

MA2907 cut total allocated bytes 20.3% on actual ext4 reclaim
versus already-qualified MA2899. Reuse typed rows only where the
existing bounded raw-buffer guard permits. Retain a maximum 65,536
row capacity between victims. Use one scanner implementation:
normal callers pass nil, and compaction alone opt-ins. Keep the
same checksums, damage semantics, ordered winners, owned frames,
retirement, sync, signed reads and physical output.

Re-test real 24,000-pin edited ext4 compaction, exact physical group
bytes, reclaim totals, signed survivors, native frame scanning,
focused normal/race plus producer identity and both Linux builds.
Publish full and incremental patches relative to exact DF91 and
MA2899 respectively, not a bundle with unqualified experiments.
