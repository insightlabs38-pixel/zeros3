# MA4258: native joint alignment eliminates Arrow's byte tax, not its record tax

The two cuts jointly restore Arrow to near End-64 input:
+104 B without parsed reuse and +64 B with it, rather than the
thin tail's +16.4 KB. That still costs two extra verified source
chunks for each Arrow metadata pair. The joint layout keeps the
newer DuckDB's ~49 KB win over End-64, with an extra source chunk.

Against the thin tail on the **768-column fixture**, joint is
same-footprint and same-chunk-count, strictly cheaper in Arrow
source bytes and unchanged in the DuckDB controls. On **192 columns**
it requires one more external component and adds a verified read
in some clients. Ext4 allocation remains unchanged on that smaller
fixture; both alternatives add 4 KiB on the wider one relative to
End-64.

The same-count condition is structural, not sufficient for a default.
At 64KiB preceding widths let x be body bytes before the wide tail;
joint adds no components relative to thin-only precisely when x
is aligned or x mod 64KiB exceeds 16KiB. Component IDs, compressed
sizes and placements can still differ. All 48 exact paired read
rows and signed controls per lane use the observed client offsets.
Source chunks are not system calls or HTTP requests. Keep separate
cold demand, metadata heap and steady service timing.
