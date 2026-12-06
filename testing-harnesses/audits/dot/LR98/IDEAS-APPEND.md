# Follow-ups

- Per-file or per-mount cost awareness could justify a tighter
  scratch cap if backed by cold and real deployment measurements.
  Do not bake in a rule based on a warm local test.
- Core scaling and smaller scratch are separate from integrity.
  Keep the original witness, block geometry, sealed hash
  continuation and frame CRC.
- Pivot to the existing fused V4 page's per-row bucket accounting
  for MA161 rather than adding a new I/O tuning setting.
