# MA3468: keep authenticated native header parsing out of the first patch
In the pinned owner the fixed table entry is 44 B and the native
stream max is 512 records, so a full table is at most 22,528 B.
A slab parser would retain exact output but must still finish reading
the entire declared table before reporting an earlier structural
error, preserving short-read precedence. For comparison, the measured
sender/receiver transport scratch already saved about 532 KB per
tiny signed stream in MA3455. Defer the smaller table candidate
unless a profile later shows it matters.

Do not preallocate from the raw chunk reader's advertised size merely
to speed up its first read. That reader intentionally buffers bytes
before verifying the signature; allocation based on unverified
length rather than bytes actually received changes failure-path
memory. Size only the later, validated native plan buffers.

The distinction between signature chaining and decoded-body checks
follows the [AWS signed-stream example](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-streaming.html).
No parser acceptance, format or default changed here.
