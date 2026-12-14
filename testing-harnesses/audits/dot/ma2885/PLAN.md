# MA2885 — DF91 grouped authority seal allocation

Closed DF91 made grouped authority storage native and packed the
resident authority index. Independently inspect the transient seal
decoder and seal-payload writer, where exact descriptor count and
serialized lengths are already knowable. Compare independent
bounded read reservation and exact write reservation, not a new
record representation or changes to grouped authority policy.

Build genuine 1 MiB groups via native authority publication for
24,000 valid pinned objects at the exact closed DF91 engine. Require
byte-identical seal payloads, native index reopen and deciding
frame equivalence, exact signed reads, and unchanged physical
group bytes. Measure full group-index reload, not ordinary GET
or whole namespace startup.
