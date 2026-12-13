# DF90 ideas (beyond this brief's scope)

- **Restore straight from a bundle (forward assembly).** Fill M-byte windows of objects from one sequential
  bundle pass (Lillibridge et al.) without importing it. Needs a new restore source and an object-order record
  index in the artifact: a product and format decision, not an optimization of import/export.
- **Encoder provenance for stored DEFLATE records.** Export re-codes every chunk (CPU per export is unchanged
  from the pin, ~2.1 s on the go panel) because pack records carry no encoder identity. A durable per-pack
  encoder identity would let export carry records proven canonical; it is a pack-format change with its own
  migration, outside DF90's compatible changes.
