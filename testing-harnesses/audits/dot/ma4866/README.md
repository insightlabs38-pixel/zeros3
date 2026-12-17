# MA4866: qualified exact length for large buffered object descriptors
Standalone, one producer stamp on pristine DF123/124. This declares an
already known JSON byte length only on the successful v1 object describe
route, from 64 KiB up to the existing default peer-body ceiling. Small
descriptors, errors, negotiation, snapshots, and unrelated S3 responses
keep their existing behavior. No extra pass or manifest/packet change.
Clients with a narrower custom limit still refuse with the same oversize
sentinel; the declared-length route can produce different detail text.

Six groups each normal/race passed, including exact canonical typed
response bytes on signed HTTP/1 and HTTP/2, unchanged intermediate
42,099-byte framing, exact 334,197-byte length for the large fixture,
low-limit refusal, replay-safe retry and snapshot-session controls.
Three focused retire-all groups, both Linux builds, and exact
forward/inverse reconstruction passed. No upstream merge.

[MA4860](../ma4860/RESULT.md) independently measured ~1.05 MB less
process allocation on a 762,296-byte descriptor for a real streamed
512 MiB object. Timing was mixed. This is not a generic latency claim.
Use one owner stamp if later composing with a server-side descriptor
specialization.
