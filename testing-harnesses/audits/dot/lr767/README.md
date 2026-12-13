# LR767: model the ambiguity of current-object retry tokens

Exhaust an explicitly small one-key model: initially present or
absent, first commit reached or lost, then up to six independent
put, restore, delete, history prune and restart events. Compare
manifest ID, existing-only publication sequence, retained history
tip, durable per-key mutation fence, and a completion receipt plus
that fence. A restore can reuse the old manifest; a delete can
leave current absence again; pruning may erase history evidence.
The model never treats expiry or a changed intent as a replay.

On 118,894 retry traces per ordinary scheme, manifest ID still
allowed 22,254 stale writes, existing-only sequence 10,615, and
retained history tip 2,311. Neither durable fence model overwrote
later state. A receipt also returned the prior result on 70,468
completed-before-retry traces; the receipt arm applied additional
expired/reused-intent controls. Counts are finite logical coverage,
not observed incident rates or a native implementation. Run
`node model.js` to reproduce. No persistence format is changed.

The distinction between a late duplicate and a fresh operation is
described in [AWS Builders' Library](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/).
[RIFL, SOSP 2015](https://www.sigops.org/s/conferences/sosp/2015/current/2015-Monterey/126-lee-online.pdf)
motivates atomically storing completion data and explicitly
retiring it rather than silently re-executing expired requests.
