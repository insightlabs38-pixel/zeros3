# Native retry recovery without a second persistent log

## What the evidence establishes

- A missing reply does not identify what the peer executed.
  [MA2630](ma2630/README.md) saw an initially absent object
  created, deleted, pruned, and then resurrected by retry.
  [MA2633](ma2633/README.md) separately found a native
  namespace fallback that replaced a later destination writer.
- [LR769](lr769/README.md) found an exact recent same-key
  change after pruning with the existing committed journal.
  [LR770](lr770/README.md) exercised punched, sealed bytes
  plus the active suffix, and caught a late create/delete.
- [LR768](lr768/README.md) rejected a coarse generation
  vector as a drop-in because ordinary batch siblings can
  invalidate one another. [LR771](lr771/README.md) models
  moving a cut only after verifying the skipped interval.

## Candidate policy, not a protocol change

1. Tie an observation to the issuing server's execution
   epoch, namespace, key, original intent and bounded
   expiry. A raw byte offset or current absence is not proof.
2. Revalidate an exact committed suffix before shipment or
   final publication; refresh only after proving no same-key
   change. Where possible, batch those reads outside the
   writer and certify just the new tail at its commit point.
3. If the proof is unavailable, expired, discontinuous,
   or beyond its byte budget, report unresolved. Preserve
   known newer state. Do not make an automatic new attempt
   on a refreshed precondition.
4. Exact visible content can establish the desired state,
   not the historical identity of the writer. An exact
   previous operation receipt would require durable operation
   identity and a different guarantee.

Before production, test how the native grouped publication
overlay participates in the final check, keep a lock-time
budget, and exercise restart/restore and protocol fallback.
Ship neither a new ledger nor a new default based on the
current controls alone.

[LR772](lr772/README.md) qualifies the test-only serial check
on real v1 and J2 writes. It admitted the known-clean target
after an unrelated change, rejected a newly created then
deleted target without a new visibility row, and reported
unknown after an actual same-directory reopen. This validates
one safe writer placement, not the native batch throughput or
a remotely transferable token.

[LR773](lr773/README.md) adds actual contention in each
layout: one of eight callers won a common key, while all
eight independent keys could advance from a shared cut.
The existing proof did not inherit the coarse model's
sibling false conflicts.

[LR774](lr774/README.md) moved the earlier exact scan outside
the serial check. With one new unrelated write, the check
read 112 B (v1) or 572 B (J2), rather than ~89 KB or ~365 KB.
A current-cut control read zero bytes. This moves, not avoids,
the earlier cost and is not a claim of end-to-end speed.
