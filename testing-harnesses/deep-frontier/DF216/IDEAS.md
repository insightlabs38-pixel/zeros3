# DF216 ideas beyond the mission

- Replicas on one host could share a stream: one response that carries each distinct range once, tagged with the consumers it belongs to, and a
  local agent that writes every rank's file. Bytes on the wire would be the union instead of the sum (2-4 times less for the replicas measured here).
  Only consumers on one host gain; across hosts the fabric would have to carry it, which this engine does not reach.
- Order by fraction of each consumer's output instead of bytes, when a job waits for all of them (DCP loads end at a barrier): the largest consumer would
  then not finish last. Priority does this by hand today.
- Restores of many hosts' files (DF178 `restore -files`) from one plan, so that interleaved ranks prove each other on the server, not only on the client.
