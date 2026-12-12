# MA2336: correct the remote block-table allocation control

The MA2333 control also paid for scratch before choosing the incumbent parser. Here controls and oversized tables go straight to the original allocator; only candidate tables within their cutover take scratch. Both paths still validate the complete index header, bounds, coder and stored lengths before exact reads. Valid isolated tables went from three to one allocation at or below the cutover, and stayed at three above it.

All 17,280 signed status/body checks matched on the same two pinned release corpora. Remote GETs and fetched bytes matched at paired medians. End-to-end allocation-count changes remained about 1% or less in each short-range lane, and timings did not show a durable broad speedup. Eight-entry scratch improved one zstd repeated-range control; four-entry scratch had slower rotating lanes and whole-only A/A spread was large in nginx. Do not select an independent patch. Keep the repro and reconsider only if profiling shows block-table allocations are a material fraction of a different workload.

Restore the raw receipt by concatenating gzip/base64 parts in lexical order, decoding, gunzipping and checking `raw/native.log.sha256`. Run `bash ma2336/run.sh` with previously pinned fixture and generator files, then `python3 ma2336/analyze.py ma2336/raw/native.log`.
