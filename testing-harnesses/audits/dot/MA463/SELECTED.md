# MA463: bounded Zstandard model setup and history are selected together
Applying MA463 to the prior selected prefix overlay yields exact Go source SHA-256 `0d69ece0beb2c0d2e8d69f45fa8becda518a4a2629606f4eb250e052e66840c0`. The patch includes the MA461 gate. Do not apply both. The format, hash collision geometry and per-read component proofs are unchanged.

- Full normal native restart fixtures, producer identity, exact sparse seeks on eight real archive combinations, and all six controls on the independent embedded-archive holdout pass (50.339s total). Mixed raw-only 4 KiB with reach remained exact at 1.41 MB allocated on the new composition.
- The bounded repeat race matrix, vet, and the stand-alone standard-library build passed. The scope patch in raw/ omits three long native restart subcases under race only; the same cases run in the full normal qualification. The earlier value-reader/predefined-table composition separately passed all eight with the original race scope.
- The [A/B history-ring measurement](README.md) isolated 9.3–40.6% fewer native allocation bytes across the eight seek panels. It is not a claim about peak process memory, whole-object storage, or service latency.

[Exact application order](../reproduce/DF49_CHAIN.tsv) and raw tests are preserved on audit/dot only.
