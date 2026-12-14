# MA3305: Move immutable pack roster work beyond epoch locks

The experiment still captures the sealed pack state, namespace
and journal at T0, and publishes the epoch before releasing
either writer lock. Enumerating the roster then needs only that
immutable state. It never observes later packs.

At a controlled cut before enumeration, a genuine signed PUT
could not finish on stock until release. It finished while the
candidate was held in both ordinary and race. An actual new pack
was excluded from the captured roster, its new manifest was
pinned, the journal reconciled its root, and signed readback was
byte-exact. Original roster membership, count and hash matched.

With 32,768 synthetic pack descriptors (28,828 sealed/live),
stock held the two locks for 6.44 and 6.39 ms. The candidate held
them 11.6 µs while total work was still 6.24 ms. At 8,192
descriptors holds were 1.50/1.62 ms stock and 5.37 µs trial.
These are ordinary local mechanism measurements, not fleet-wide
writer percentiles. The signed cut uses real files; the size
sweep uses synthetic immutable descriptors. Hold this lab
stamp until a clean version passes on the new owner.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
