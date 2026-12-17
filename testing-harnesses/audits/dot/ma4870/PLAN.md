# MA4870: stream wide current-object descriptors from verified compact rows
HeadObject normally materializes a served manifest's chunk references,
then v1 describe copies them to another typed slice and marshals all
JSON. The existing headServed already has digest bytes and offsets
under the same manifest-cache validation policy. Add a trial only for
wide current-object reads without closure expansion. No version,
snapshot, archive, or closure behavior changes, and no weaker manifest
validation or new source of digest text.

Use the same already-known-length buffered writer in both controls.
For the candidate, serialize exactly the original typed header, borrow
only the immutable compact digest bytes from headServed, derive length
with fixed hex width and decimal sizes, then stream canonical JSON
in bounded buffers. If format/width isn't eligible, preserve the existing
response. Real signed HTTP/2 on the 512 MiB repeat-block object, 8k+ refs,
no closure and empty/short controls; also check closure fallback after
the candidate is toggled. Evaluate exact bytes, declared size, allocation,
wall and process CPU. No production or zero-copy claim from the prototype.
