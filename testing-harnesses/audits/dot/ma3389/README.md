# MA3389: instrument real shared opens with mixed journal traffic

MA3383 checks window geometry and comparisons. This native follow-up
measures the covered read requests on actual journals written by the
integrated owner: dense PUT units, a trailing burst of multipart
frames, and multipart frames between unit clusters. No simulated
read latency. Compare logical bytes and number of verification I/Os;
fetch all objects through signed GET on the same live shared view.
Report extra reads from gap cutting separately from safe tail trimming.

## Verified real replay
All 216 signed GETs in each of ordinary and race matched. The
dense journal read 2,438 B in one covered read in all arms. A
trailing multipart burst used 171,200→2,438 B with tail trimming,
still one read. Multipart activity between unit clusters was the
counterexample: tail trim was flat at ~270 KB and one read,
whereas cutting gaps read 2,438 B but required four reads. These are logical comparison
bytes and read calls during shared open, not disk bytes or
end-to-end wall time. Keep gap cutting experimental; advance
only tail trimming in MA3396.
