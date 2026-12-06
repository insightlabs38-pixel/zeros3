# Follow-ons

- Test a transparent streaming transport: fixed 32 KiB metadata
  blocks, original native stream body and original footer. Reconstruct
  input to the existing verifier, not a second snapshot parser.
- Compare full pipeline encode, decode, archive bytes and untouched
  data transfer against external gzip. No dictionary complexity.
- Bound decompressed block sizes, exact grammar/EOF and malformed
  transport refusal without changing any native bundle proofs.
