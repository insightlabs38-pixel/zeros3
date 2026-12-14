# MA3303: Price repeated-chunk digest reuse without changing chunking

The repeated-entropy literature removes equal-byte spans to save
downstream work. Keep format, chunk boundaries, S3 whole-object
SHA/MD5, CAS publication and reads exactly as they are. In the
serial ingest lane only, test a per-object one-entry chunk SHA
memo indexed by byte and length. It may return a prior digest
only after comparing every byte of this input. Last/middle/first
probes are fast rejects, never proof. A long almost-uniform
false positive disables costly probes for the rest of that stream.
No cross-object state and no change to pipeline workers.

Require exact SHA for all uniform byte values, lengths and
near-repeat tails, exact signed PUT/GET, ETags and baseline chunk
digests on real curl and random/zero/almost-zero controls. Report
end-to-end local PUT timing with duplicate stock and deliberately
warm dedup history. No physical or remote speed claim.
