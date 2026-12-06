# MA155 candidate: exact dictionary trial workspace and allocation

DF33's selectNativeDict probes several same-pack dictionaries without
preserving trial bytes, yet encodes every probe into a nil output and
constructs a fresh 1.5 MiB LZRC matcher for each candidate. Audit
independently reusable private per-worker output scratch, safe reset and
reuse of matchers across sequential dictionary trials, and duplicate
candidate scoring only if byte-equivalent context can be proved. Review
repeated input reads from the same verified compact batch separately;
bound any retained borrowed data.

Keep the candidate shapes, no-dictionary comparison, fixed budget,
candidate net cost, tie-breaking, stable dictionary streams/model, and
published exact records. Candidate output buffers must not touch the
dictionary streams retained for final encoding. Test legacy and multiple
COVER suffix sizes, actual mixed/native packs, low/no gain controls,
dictionary transitions, and admission/estimated versus actual final
file byte parity. This concerns within a single select invocation, not
a persistent plan/dictionary cache (avoid repeating DF24).
