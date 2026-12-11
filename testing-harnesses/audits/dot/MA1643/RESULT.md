# MA1643: attribute allocation on DF77/78 checkpoint opens

Stock DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`.
8,192 actual namespace objects. Compare a quiet checkpoint and
a checkpoint plus 512 overwrites. For each, profile 36 real
opens of the same store; check the checkpoint was adopted and
read back an exact retained object. CPU sampling and differential
allocation data are from one host and are not cold-disk results.

| Lane | Mean allocated B/open | Transaction-unit scan and decode share of sampled allocation |
|---|---:|---:|
| Quiet | 20,029,142 | 79.6% |
| Suffix | 21,119,152 | ~80% |

Segment scans and read/decode of authenticated units dominate
allocation, not the bucket-count loop tested in MA1638/MA1640.
The quiet line profile attributes 144.76 MiB across the run to
growing the record list and 49.88 MiB to the fallback digest map.
CPU samples are led by syscalls and SHA-256, which are not
automatically avoidable. Reuse unchanged HMAC verification
workspace where we have a result ([MA1644](../MA1644/RESULT.md)).
Next isolate safe record-list sizing and full-digest fallback
cost without changing any validation or container bytes.
