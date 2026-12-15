# MA3640: direct pretty JSON on the bounded histories path
Use the existing snapshot JSON string escaper, append decimal
and RFC3339Nano, and preserve array framing/field order.
Exact normal/race output hashes; controls include malformed
UTF-8, escaped HTML, Unicode, empty output and deleted
versions. This is formatting only, not history read latency.

65,536 rows comparing two bounded encoder stocks, not just
the initial all-array encoder:
- Plain: 15.80 to .067 MB allocated, 101–107 to 22 ms.
- Escaped: 15.80 to 4.25 MB, 110 to 33.6 ms.
Each of five paired rounds beats both bounded stocks, on
both large fixtures. The input rows are held constant and
the receiver retains no output body. MA3652 qualifies the
clean direct writer only through the existing large-history
guard; small/text CLI paths retain their existing behavior.
