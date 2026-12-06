# MA222: The decoded timestamp loses original width

**LIMITED: expose width during existing verification if needed, not
in an added JSON scan.** LR145's stable planning charge requires
the input spelling. Legal examples of the same UTC instant had
20, 24 and 25 wire bytes (Z, explicit .000Z, and +00:00);
all three can re-marshal as 20. A parsed time cannot be used to
compute the exact charge adjustment for imported representations.

On actual native JSON and ZMF2 fixture outputs, 26,400 independently
verified observations reproduced the expected timestamp span.
Another 21,600 shape probes include wire spelling controls.

| 1,024 references, native controlled manifest | Time/op | Heap/op |
|---|---:|---:|
| Existing full JSON decode | 323 µs | 124,659 B |
| JSON observation only, via RawMessage | 153 µs | 60 B |
| Binary field observation, after native validation | ~23 ns | 0 B |

At one reference JSON observation was 2.63 µs and full decode 3.04 µs.
Allocating less than a full JSON decoder is not the same as removing
a second lexical pass. Retaining both would make this large-manifest
fixture's JSON work roughly 47% slower in the measured activities.
The simple binary view skips only the first five length-prefixed
strings, no matter the subsequent references. This is a bounded
post-verification view, not a native reader or payload checksum.

No engine patch. If the stable-bound work moves forward, retain the
field's wire width where the decoder already consumes it, and keep
the authenticated input and original receipt unchanged. Existing
canonical provenance can serve as a separate optimization gate;
do not assume generic imported manifests are canonical.
