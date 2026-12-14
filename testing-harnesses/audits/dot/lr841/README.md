# LR841 · Full tags in six bytes, or truncation after build

DF94's 32-bit prototype changed which anchors survived insertion. Its
four-slot quota compares full 24-bit tags, so a low-eight-bit tag
cannot replace them without a construction change. A six-byte cell
(24-bit offset+1, 24-bit tag) preserves all fields through 16 MiB minus
one byte of aggregate input; larger indexes must keep the wide cells.

Replayed the DF94 rolling hash, insertion and probe order over
compressed and unpacked prefixes from three actual release pairs:
1,179,558 exact lookup comparisons and identical six-byte build
cells. The six-byte table used 3 MiB versus 4 MiB, modeled with
unrounded allocation. A foil dropped two of six anchors when the
tag was truncated during build. Truncating only after a full-tag
build preserved verified windows but added 367–1,196 candidate
checks per 196,593 probes. This second variant may hurt a negative-heavy
or windowed reader; don't apply it to a ReaderAt source.

MA3051 tests the six-byte in-memory candidate natively, with wide
fallback and no change to reuse of pooled wide tables.
