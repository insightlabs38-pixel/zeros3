# MA2630: test the absent-object edge of lost-reply recovery

A first creation and a subsequent ordinary delete can leave
the same visible absence as when no creation occurred. In an
owned signed fixture start two objects absent, forward and
complete the batch, then delete the first object before losing
the response. Check that recovery does not quietly resurrect
it and the other file stays exact. This is separate from the
existing-object restore case: an observed publication sequence
for a live record does not automatically fence an absent key.
Do not change legacy behavior without evidence and a real
same-key token or an explicit unresolved result policy.

[Amazon Builders' Library: Making retries safe with idempotent APIs](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/)
describes the analogous late retry after a resource has already
been deleted. Naming a write operation rather than projecting
only current state can preserve its original outcome. For
ZeroS3, a durable same-key delete fence or a committed
operation receipt would need to survive the retry period.
Retained history alone can be pruned, and is not an exact
fence; reporting unresolved on old peers is a separate policy.

[RIFL, SOSP 2015](https://www.sigops.org/s/conferences/sosp/2015/current/2015-Monterey/126-lee-online.pdf)
is a useful precedent for a future design: commit the per-item
completion result atomically with publication, bind a retry
identifier to the exact intent, and retain or reject it for a
defined retry window. An expired receipt is not permission to
re-execute. This audit does not add a journal record or select
that protocol.

On the sealed MA2615 base, both repetitions recreated the
exact deleted object with and without archived history. In each
case the sibling remained exact and the run reported two synced
and zero failures. All three original owner lost-reply controls
passed in both repetitions. The deliberate regression assertion
is why the logged test process exits 1.
