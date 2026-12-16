# MA4254 (after MA4238): does one verified carry pay for its live bytes?

Stage only if the exact native and restored signed MA4238 controls
pass. Compare the uninstrumented owner and a clean one-boundary
carry. No public caller shares this state. Seed only the next
exactly adjacent call on the same verified body; cap target bytes
at 256 KiB and clear on failure/gap/end/nonadjacency. Price producer
and consumer counters separately; no unverified fallback.

On the two archived numeric histories re-presented as current in a
disposable test store, replay 4/128/512 KiB and whole-object signed
reads under 1/8/32 concurrent bodies. Preserve immutable target
and base identities and attest unchanged source bytes. Rotate warm
and cache-disabled paired controls, capturing process CPU,
allocations, and live retained memory under comparable concurrency.
Holding one 256 KiB window per active body is not a total heap claim.
A reduction in upper raw-base work with identical packed traffic
can justify a copy/CPU gain only if those measurements corroborate
it. Hold on small/split regression, noisy timings or growth in
aggregate retained memory. No rewrite or signed-format change.

Avoid comparing different optimizer decisions across test binaries:
prepare each restored signed target with one pristine producer,
record its immutable target/container/base digests, and open that
same persisted store with each reader. A synthetic signed handler
transport may verify exact chunking without network jitter, but
report it as in-process. Measure steady CPU and allocations without
blocking the writer; independently gate live retained heap while
the same number of writers are held at their first successful write.
Do not treat backpressure-lane timing as throughput. Keep the direct
small-range guard and measure it explicitly rather than inferring a
non-regression from zero base bytes saved.
