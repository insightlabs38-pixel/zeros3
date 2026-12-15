# LR906: Reuse checked replay input without weakening the global order

[PromTCS FAST'27 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-kong.pdf)
§3.5 partitions independent time series across logging lanes
and fences their data publishing and cleaning by per-series
persistent sequence. ZeroS3's shared bucket, history, upload,
journal checkpoint and replay order make that independence
an assumption, not a transferable result. Do not shard commit.

Instead price non-retained replay frames already resident in
the existing buffered reader. Validate the same header, payload
CRC and sequence, synchronously invoke the same callback, then
discard buffered bytes. Scratch copy remains when a frame spans
a fill; retained readers always keep independent bytes. No
precaching, lookahead, on-disk format or recovery rule change.

Test paired scans of actual native logs, suffix truncation,
a controlled callback failure and full actual owner reopen
against exact current and historical namespace dumps. Compare
repeated scan CPU/alloc separately from full replay.

Only QA shrinks the read buffer to 4 KiB to force a real
frame crossing. Price the ordinary 1 MiB buffer unchanged.
