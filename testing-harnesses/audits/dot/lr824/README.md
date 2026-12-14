# LR824 · Separate physical read order from published pack order

[ACOS, FAST '26](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
§3.3 ranks compaction candidates by deleted bytes after a grace period.
[TapeOBS, FAST '26](https://www.usenix.org/system/files/fast26-wang.pdf)
§4 batches by physical partition and offset for tape restores. The
mechanism tested here is only separation of read order from result
order. Tape seek costs and ACOS parity costs do not transfer to
local ZeroS3. The publisher abstracts for
[MiDedup, TPDS '26](https://ieeexplore.ieee.org/document/11458742)
and [RAR, FGCS '26](https://doi.org/10.1016/j.future.2026.108788)
suggest keeping fragmented and physically local holdouts separate.
No throughput figure is borrowed from those settings.

Replay five controlled address geometries, two deterministic seeds,
and windows of 1–512 requests. Return each payload to its original
ordinal. Charge buffered result bytes and gap reads. Model one
worker's existing eight-entry FIFO handle table; pack switches alone
are not equivalent to opens, read requests, or physical I/O.

A 128-request zero-gap window held request bytes. In the native-local
shape it removed 16.5% of modeled calls but did not reduce opens;
the striped, seven-way and sparse shapes cut switches greatly with
no open reduction. The adverse 23-way fanout changed 18,432 to 3,312
modeled opens, with identical read calls/bytes, at about 0.65 MB
buffered. Crossing small gaps added 55% read bytes on the local
shape. Exact ordinal replay in every arm; not measured disk traffic,
native latency, or a storage-format result.

Hold universal scheduling and gap reads. Advance only if native
existing-handle misses show the wide-fanout regime on a real
partly-dead rewrite. Keep output ordering and verification gates.
Reproduce: `node lr824/schedule-model.js`.
