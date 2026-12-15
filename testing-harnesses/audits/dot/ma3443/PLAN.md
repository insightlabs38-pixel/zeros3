# MA3443: clean bounded quarantine with a real crash boundary
Qualify the MA3438 bounded streamer, only for large tails, preserving
the existing old-byte cap, EOF-prefix semantics, file publication,
parent sync, and redo writes. Keep small tails on the original
path. On a read failure, do not publish partial bytes; remove the
newly created empty quarantine directory when possible. Stop an
actual child process after the immutable quarantine is visible
but before journal mutation, then verify byte-for-byte recovery
from that image and exact persistent diagnostics.
