# LR903: Retain the recovery witness, not the material that produced it

- [Oxbow, OSDI 2026](https://www.usenix.org/system/files/osdi26-kim-jongyul.pdf), §§4.4–4.5:
  a self-contained durable staging record plus a specific durable journal prefix supports recovery; independent background work relies on the identified prefix. Its DMA and hardware do not transfer to ZeroS3.
- [XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf):
  a shared log can remove cross-layer write repetition only after coordinating the reader/recovery lifetimes. TiKV's replication redundancy and economics do not transfer directly.
- [WOFS/WOLVES, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf), §§4.4–4.5:
  metadata records are checksum-protected and recovery discovery is coarsened separately from semantic validity. Old create records cannot concur with a reclaimed invalidating unlink and revive a name.

Inference for DF99/100: distinguish durable transaction-unit/visibility
records from their short, runtime-only predecessor witness. Do not drop
either disk copy or change when a shared reader may trust the prefix.
The engine currently retains all newly concatenated bytes merely to
remember 32 at the end. [MA3324](../ma3324/PLAN.md) tests an independently
owned suffix against byte boundaries, exact physical journal reads, new
and old shared readers, fault visibility, seals and reopening.

Follow-up hypothesis only: price total duplicate *durable* frame bytes and
replay cost under ordinary one-entry batches and grouped wide batches.
A ref-only format or earlier reclamation would need a separate recovery
proof, mixed-reader compatibility and a demonstrated disk win. No
new dependency, format, ordering or learned checkpoint policy here.

Transfer limits after reading the full sections:
XLL §4.2.3 uses the persisted applied index, not the fresher
in-memory watermark, and also checks KV locator liveness
before reclamation. Its principal performance evaluation
typically disables GC (§5); the separate full-GC sweep uses
synthetic live fractions (§5.5). Do not adopt either result
as ZeroS3's mixed compaction economics. Oxbow's staging
transactions can repeat data to remain recoverable from the
named journal prefix. One copy is not an invariant by itself.
[LR905](../lr905/PLAN.md) now prices native duplicate bytes and
tests the data that replay recovers after a journal suffix loss.
