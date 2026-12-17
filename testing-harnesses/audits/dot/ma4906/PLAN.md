# MA4906: deferred read-only audit, repeated availability validation

Independent follow-up beyond the peer-descriptor work. The CDC fallback
of CopyObject and RestoreObjectVersion checks CAS presence for every
occurrence, including repeated digests. A repeated object can have
thousands of references to a handful of physical chunks. A candidate
bounded cache of confirmed digests could avoid repeated loose stat or
packed locator lookups. Keep full digest equality and validate the
first occurrence, maintain first-failure ordering, and never cache
across operations. Cap memory; collision means miss, never a false hit.

Do not write a candidate yet. First trace reference lifetimes in the
publisher, HTTP operation/write epochs, GC/repack drain barriers,
authority transitions and direct Store callers. Confirm whether any
legitimate transition can make a previously verified digest unavailable
before the captured root publishes. A request epoch alone is not enough
evidence; a repeat's later observation must not be deliberately lost
under a supported transition. Direct Store callers without an already
registered epoch would require the original path unless a safe common
contract can be proved. Do not weaken availability guarantees.

Separate authority lead: authAvailable first probes authLoad, rereads
the record for a size/error check, then collects closure chunks with
a.mark and validates them afterward. Those reads and collection have
observable generation/error ordering. Profile before touching them;
streamed checks must retain closure error precedence and cannot run
under an unreviewed traversal/cache lock. Use distinct physical loose,
packed and authority fixtures, repeated and all-distinct controls,
and real signed copy/restore readback. Hold until the invariants
and cost are measured independently.

Initial code audit found a reason not to assume the optimization is
safe: maintenance swaps the active pack index before the reader
epoch drains and before physical unlink. A later CAS lookup can
therefore observe a different published locator view inside the same
operation. The safe existing pin-before-check protocol is different
from merely holding an operation epoch. This observation is not a
reproduced CopyObject failure. Keep the repetition cache on hold
unless the complete source-root/publication contract proves equivalence.
