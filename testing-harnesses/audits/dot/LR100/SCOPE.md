# LR100: scan locality vs queue width for verified LIST metadata
Incumbent: lexicographic request-local one-slot handle, MA162. Compare four
lexical handles, sorted pack/offset hints restored to lexical order, P2/P4
lexical chunks and cache-hot positive control. Use immutable real packs
with monotonic and interleaved object names, plus loose-file control.
All methods must call the selected manifest timestamp verifier, must not
insert into mcache, and return errors in logical order. No claim that
parallel work preserves early return before later metadata reads.
Measure actual manifest-only stage and end-to-end response, no synth only.
