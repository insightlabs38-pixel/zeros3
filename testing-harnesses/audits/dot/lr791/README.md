# LR791: put the real 64 MiB verification budget under pressure

LR790's ordinary release histories fit before reaching 256 KiB.
Here two or three objects concatenate the same original CMake/curl tar
bytes in different rotations. This is a controlled reorder of real
data, not a claim about ordinary release snapshots. ZeroS3 performs
real ingest, CDC planning and whole-object digest verification.

| Rotation count, policy at 64 MiB | Reads | Indexed stored-byte estimate |
|---|---:|---:|
| Two, stock | 1,921 | 261.26 MB |
| Two, count score | 1,874 | 261.17 MB |
| Two, stored-byte score | 1,923 | 261.23 MB |
| Three, stock | 2,438 | 325.78 MB |
| Three, count score | 2,239 | 341.88 MB |
| Three, stored-byte score | 2,498 | 327.88 MB |

The count score saves ~8% reads but charges ~5% more stored bytes in
the three-rotation case. The stored-byte score does not consistently
reduce bytes. Neither merits a default. All 64 MiB schedules recomputed
both or all three object digests; the two-rotation case also passed under
race. Five budgets are in the receipts. A few nonpacked chunks use
logical bytes as a proxy; this is not measured disk or network traffic.

Next, isolate changing *member order* while keeping the exact existing
admission policy. [LR793](../lr793/README.md) found room in shifted traces.
