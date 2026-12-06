- Compare 64/128/256 row windows after the grouped read gate; stop at the first
  window with a logical error and bound work after an unavailable manifest.
- Test mid-page changes in locality (monotonic head, interleaved tail) before
  shipping a prefix-only heuristic. Include hot prefixes over cold tails.
- Measure authentic remote-tier behavior separately if future authorization and
  fixtures permit; local syscall gains cannot be taken as network evidence.
