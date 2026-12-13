# Move prefix construction out of packMu without accepting stale hints

Use the proven MA2738 representation. Allow one speculative builder
on an immutable snapshot, before the publication mutex. Under the
mutex adopt the result only if the still-referenced pack prefix is
the same backing slice, still long enough, and not already covered
by a newer hint. Otherwise use the current exact fallback. A copied
same-contents prefix is intentionally rejected. Use focused segment
seal/reload/retire controls and actual concurrent new/duplicate
publication through an 8,192-pack store. Race and exact reopen
required; any claim about mutex tails requires a separate timed gate.
