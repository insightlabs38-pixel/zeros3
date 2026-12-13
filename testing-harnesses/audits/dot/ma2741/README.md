# MA2741: build a candidate lookup prefix outside the publication lock

Follow MA2738 with a one-builder guard. The old immutable snapshot
remains referenced. Under the lock adopt a prepared filter only for
the same backing prefix, a long-enough table and no newer filter.
Copied/reloaded/truncated prefixes take exact fallback. The patch
also avoids in-lock builds for temporary segment registrations.

Eight focused and eight race groups passed. This includes manual
prefix adoption/invalidation controls, native 2,080-pack replay,
and four concurrent writers publishing 576 new and repeated packs
over a frozen 8,192-pack registry. Exactly 8,768 packs remained and
every new payload matched after reopen. An 8,704-row filter was
still retained at the end of both runs.

This is a follow-on patch against the exact MA2738 engine, not a
replacement for the original holdout. MA2742 instruments actual
waiting and held time. Defer any lock-tail claim until that paired
physical run completes.
