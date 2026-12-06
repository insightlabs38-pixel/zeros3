# MA165 next: exact owned buffers for multipart fallback pack records

Test a private bounded chunk buffer and descriptor, only for the serial
multipart fallback reader that copies before advancing. Separate serving
validation from maintenance proof flags without changing either contract.
Compare raw/compressed native pack records, verified loose fallback,
non-uniform part seams, and no alias past a read. Qualify exact output
refs, caller bytes, SHA, no publication after failed read, normal CAS
and proof regressions. Publish only audit/dot; no format changes.
