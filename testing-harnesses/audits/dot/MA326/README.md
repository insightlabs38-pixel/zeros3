# MA326: Combined sync patches on real signed loopback transfers

**Measured, no further engine change.** Compare the integrated MA321/322/323
path against stock scan, planner and missing transfer scheduling, with the
same authenticated discovery, negotiation, commit and server implementation.
Cold, fully reused and sparse mutation cases each start from an isolated
disposable store. Setup and result readback are outside timed scope.

| Transport and active case | Wall candidate / stock; A/A | CPU candidate / stock | Allocated bytes stock → candidate |
|---|---:|---:|---:|
| v1 cold | 1.080; 1.025 | 1.072 | 81.93 → 68.67 MB |
| v1 fully reused | .986; .972 | 1.003 | 28.18 → 14.85 MB |
| v1 sparse edit | .976; .974 | 1.025 | 28.67 → 15.30 MB |
| Bulk cold | .954; .946 | .963 | 30.25 → 16.95 MB |
| Bulk fully reused | .856; .916 | .895 | 27.96 → 14.75 MB |
| Bulk sparse edit | .856; .989 | .842 | 28.35 → 14.99 MB |

Five rotations; 90 real signed end-to-end comparisons. All statistics
and committed bytes matched: 12 MiB uploaded cold, exactly zero reused,
112,493 bytes after the same 16 KiB edits. Linux loopback, no claims about
a real network or every file type. The allocation benefit transfers
end-to-end, but latency is mixed; cold v1 did not speed up here.
