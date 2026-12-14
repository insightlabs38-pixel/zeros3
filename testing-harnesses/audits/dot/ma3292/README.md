# MA3292: Standalone direct hedge readiness

Apply the [patch](sealed-df9798-direct-hedge-ready.patch)
to DF97/98 close `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`. The
[inverse](reverse-df9798-direct-hedge-ready.patch) restores exact
owner bytes. This is independent of grouped hedges and the
verified-span promotion experiment.

One pending page already exposes the ready event; do not relay
it through a goroutine and two channels. For a one-input page
vector, reuse its pointer view; other vectors still use the
original filtered selection. No changes to request budgeting,
retry, remote cache ownership, verification, or storage format.

[MA3281](../ma3281/README.md) and [MA3290](../ma3290/README.md)
price the local no-network call overhead. The clean scope does
not take the borrowing path for multiple input pages, where
timing was mixed. No provider latency or bandwidth claim.

The exact stamped engine is `09a2a04dba17d70b89b5e6d7f154d17c25807caa`.
All 14 focused groups passed in ordinary and race lanes; Linux
amd64 and arm64 built. The inverse restored the pinned owner
blob. The raw receipts record the producer, suites and outputs.
