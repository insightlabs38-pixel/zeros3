# MA233: Rotate a checked locator checkpoint without keeping its old log

**PROMISING offline protocol.** LR151 assumed a trusted checkpoint
anchor. This preview exercises a durable current descriptor that
binds base file SHA, generation and old chain seed to a new log and
its committed tail. Publish the pair before retiring any old file.
Keep MA231's offline writer and reader fencing as a required input.

Seed 279 locators in nine generations. At six suspended process
boundaries and a no-stop control, the same complete map reopens.
Before pointer rename the old generation is used; after rename the
new checkpoint and empty successor log are enough. A retire and
re-add after each recovery advances to generation 11 with the exact
map. In activated cases the first replay suffix is two records
(194 B) instead of the whole 13,217 B log. Checkpoint bytes still
have to be read; this is not a 98.5% whole-open saving.

Retry does not reuse a partially installed generation's name. Rebuild
a newer checkpoint, validate it, then reap recognized stale fixture
files. The unrelated note file survives. A missing committed base
is never replaced by the still-readable old generation.
All seven sequences passed the process repeat and focused race.

No power-loss simulation or engine integration. Production needs a
persisted feature fence, recovery rules for the actual Store lock,
explicit ownership of old paths, and actual page lookup/GC integration.
See [reproduction](REPRODUCE.md).
