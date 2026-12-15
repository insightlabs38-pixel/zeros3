# MA3764: one-pass verification carries through actual reopen

On the DF106/107 owner reopening the exact archived 6.27 MB
checkpoint, with application namespace cache disabled, whole-open
logical reads fell from 32.89 to 26.63 MB. Allocation went from
11.55–11.56 to 10.47 MB. Median elapsed was 23.79 versus
24.32–25.20 ms, with three of five paired wins against both stocks.
The 16 MiB cache control used its original route and exactly the
same logical read count. No cold-device or blanket elapsed claim.

Native normal and smaller race runs adopted the same generation,
matched the queried history scope exactly, and kept both journal
and checkpoint bytes unchanged. Stock validation order for full
digest and logical rows is preserved in the candidate; MA3780 adds
clean shared validation and corruption/fallback/recovery gates.
