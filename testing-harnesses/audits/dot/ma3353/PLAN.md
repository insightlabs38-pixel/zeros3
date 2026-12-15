# MA3353: measure when fixed-vs-dynamic selection can be decided early

The byte-tie rule permits a sufficient certificate: if the fixed
byte count is no larger than a lower bound on dynamic bytes,
the incumbent chooses fixed. If both exceed the size limit,
the incumbent rejects. Use the natural zero-bias policy only.

A dynamic block has at least 29 fixed header bits, then code-length
coding for at least 259 entries. Each RLE symbol covers at most
138 entries per 8 bits at best, so the run portion needs at least
16 further bits. Each nonzero frequency costs >=1 bit; where a
tree uses three or more symbols at most one has length one.
This gives a lower bound of 2 times the tokens minus the largest
frequency. All common match extra bits are added separately.

The hosted model verifies the relaxed run-length and weighted
tree bounds, not speed. [MA3349](../ma3349/PLAN.md) checks actual
natural pack outputs and counts eligible real records outside
timing. Do not change the writer unless prevalence pays for
collecting the frequency statistics.

[RFC 1951 §3.2.7](https://www.rfc-editor.org/rfc/rfc1951.html#section-3.2.7)
defines the encoded length and run fields; the two-distance
minimum used here is the ZeroS3 writer's rule, not a general
DEFLATE requirement.
