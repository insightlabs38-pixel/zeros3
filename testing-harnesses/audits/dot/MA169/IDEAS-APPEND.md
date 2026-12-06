# Follow-ons

- Determine whether whole-drained-queue acknowledgment holds already
  durable/applicable work behind later, unrelated fences. Measure
  journal sync, apply/ack gap and per-class request tails separately.
  A candidate must never expose a request before its own group is
  durable and applied. Scope panic poisoning to genuinely unresolved
  requests only, or retain baseline conservative semantics.
- Interleaving roots with parts destroys some group capacity even under
  the safe multipart-only change. Compare an exact ordered mixed group
  with its separately prepared state effects only if the measured
  queue result warrants this complexity; do not reorder terminal work.
- Test joint compact records and batching only after independent
  qualification; a lower byte budget does not substitute for fewer
  Sync calls, and grouping might change write volume independently.
- Repeat on genuinely durable hardware or a controlled block-device
  emulator before changing defaults. Current ambient backend provides
  almost no measured file Sync time.
