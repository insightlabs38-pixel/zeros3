# MA1839: Bound plain transport decoding scratch to the worker

Standalone patch for DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`.
For eligible independent DEFLATE records of 16–256 KiB logical length,
supply bounded scratch to the same exact-length and SHA-256 decoder.
The pack writer still receives the unchanged original encoded payload.
Other codecs and small/oversize records use the incumbent path.
Clear the scratch when a parallel compressor returns to the shared pool;
it is not a new retained cache or disk-format change.

Zero-fuzz application reproduced the tested engine; one regenerated source
stamp, unchanged producer sums, 5 focused tests, 4 race checks, and Linux
amd64 and arm64 builds. The Go-source fixture preserved exact stored
payloads and signed reopened reads. Existing plain recompress, raw carry
and pipelined equivalent-pack checks passed. No full suite run.

[MA1835](../MA1835/) measured separate test-only prototypes; the in-scope
Go-source fixture allocated 27.38→19.90 MB, but this is not a throughput
claim or a measurement of the clean worker-pool release policy.
