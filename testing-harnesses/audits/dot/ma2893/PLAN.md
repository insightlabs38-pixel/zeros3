# MA2893 — Apply bounded reclaim scratch to real grouped-record compaction

MA2888 measured exact selected frames, but used simulated winners.
On the sealed DF91 authority baseline, use one bounded scratch for
eligible mostly-dead sealed groups and copy each surviving frame into
an owned per-group arena. Keep full native scan/CRC, winner lookup,
outside-history tomb check, publication order and sync. Read all
declared bytes or fail closed on a changed eligible file.

Publish 24,000 real records on ext4, retire nine of ten authority
pins through the normal API, then restore only the exact group
fixture outside each timed compaction. Compare exact native
AGReport, resulting group bytes, signed ranges, and deep verify.
Stock remains for larger or more live groups. Do not publish a
clean production patch until this real path is qualified.
