# LR1012: the real client asks for 16 KiB, then the missing prefix

DuckDB 1.4.2 evaluated six genuine queries against both pinned MA4204
files through a tracing fsspec adapter. All 36 cases (three prefetch
profiles) matched local-file SQL results. These are client file-interface
reads, not actual HTTP, ext4 I/O or service timing.

| Default footer reads | First request | Only remaining prefix |
|---|---:|---:|
| 192 columns | 16,384 B | 119,741 B |
| 768 columns | 16,384 B | 162,364 B |

Every measured query had the same footer pattern; data requests differed
with projection and prefetch. Turning prefetch off requested the 8-byte
trailer then all body bytes. This sharpens the [pinned reader source](https://github.com/duckdb/duckdb/blob/v1.4.2/extension/parquet/parquet_reader.cpp#L95-L124):
the file interface did not read the overlapping suffix twice.

Native frame **replay** (not measured service traffic) shows why
End-64's isolated suffix success does not directly transfer. The two
default requests split a 64 KiB terminal body component, duplicating
65,536 bytes if cache state does not survive. A terminal 16,376-byte
body component (16 KiB including the inline trailer) with preceding
64 KiB frames eliminates that overlap: 201,653→136,117 and
244,276→178,740 logical bytes, 4→3 and 4→4 frame touches. With ideal
cross-request component reuse both layouts already price the same
body union; wider file prefetch-off also incurs one extra small-frame
touch. This is not a new default. [LR1018](../lr1018/PLAN.md) checks the
recent reader; native paired signed/cached controls remain necessary.
