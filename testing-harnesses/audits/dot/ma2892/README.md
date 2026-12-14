# MA2892 — Exact older-group membership under heavy native churn

For 64 real keys, 384 legitimate grouped pin generations each
created three ext4 group files. Removing only adjacent duplicate
older sequences reduced retained memberships from 24,512 to 192.
Full group-index reload used 0.777× CPU, 0.777× wall and 0.948×
allocation in every one of seven pairs. Allocations numbered 45%
of stock. All live-byte accounting and exact deciding locations
matched, not just whole-store counts.

Actual retire and compact on cloned stores compacted three groups
and yielded the same physical group tree and AGReport. All 128
signed ranges matched. This is a repeated-record workload gain,
not a blanket fresh-store speedup.
[MA2896](../ma2896/PLAN.md) qualifies the independent set patch.
