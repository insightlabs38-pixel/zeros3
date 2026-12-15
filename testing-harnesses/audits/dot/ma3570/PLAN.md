# Price reuse of known canonical digest text during assembly
The fallback multipart assembler verifies/decodes an original
chunk-ref string, then needlessly allocates a fresh lowercase
hex string when it reuses that exact chunk. Keep the original
immutable string only after successful parse and when the
existing adoption decision supplies exactly that digest;
re-encode legacy uppercase and re-hash new seam chunks.
No CAS reader, checksum, mutation, proof or format change.
Compare actual assembled parts including irregular seams,
packed and loose stores, explicit uppercase canonicalization,
and existing API-path multipart tests under race.
