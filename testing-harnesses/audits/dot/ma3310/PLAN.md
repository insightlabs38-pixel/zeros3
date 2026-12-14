# MA3310: Combine the online epoch captures on the new owner

The signed MA3301 empty-upload filter and the deterministic
MA3305 roster-unlock cut target separate causes of online T0
writer contention. Their touched contexts are unchanged in
DF99/100, but their old stamps are incompatible. Generate one
new optional stamp from the attested DF99/100 owner. Publish
the pin epoch while both locks are still held, then derive only
the immutable old pack roster before returning. Keep zero-byte
parts, explicit late pins, and canonical journal/graph handling.

Qualify real signed T0, post-cut and zero-byte cases; graph and
memo equivalence, concurrent writers, GC, producer, inverse
and both Linux builds. Report laboratory lock time separately,
because roster construction still does the same total work.
