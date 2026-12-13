# LR770: native journal rotation and fresh-tail evidence

Reuse LR769's committed suffix experiment after actually
sealing and hole-punching the journal prefix. A logical
reader must still see changes after history pruning; a raw
reader over the punched region must not supply proof.
Then create and remove a second key after the first read
cut. Its apparently unchanged absent state cannot justify
replay, but reading only the newer suffix from the ordered
mutation lane should reveal the change.

This is a read-only experiment on an owned store, not a
supported token or production replay mechanism. Grouped
publication overlays and process epochs still need separate
qualification before any writer integration.

Both compact modes passed focused and race checks. The
initial proof read 22.8–25.1 KB across the physical seal
boundary. Once the second target was created and deleted,
the extra logical suffix was only 251–534 bytes and found
the late change. The raw punched file did not validate.
No production token or lock behavior was added.
