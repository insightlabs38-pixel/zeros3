# MA2651: bounded exact-roster prototype on real signed source descriptions

The source-side experiment is negotiated separately from
destination projection. Advertise support, request it only
when the source does so, and encode each matching ordered
list once. Compare the whole list before sharing and keep
the earlier per-item default for peers that make no such
request. Clear bounds and content validation still apply;
another lookup cannot accidentally consume a roster id.

Test 200 real wide aliases against the actual 16 MiB
response limit, complete real signed replication of
two archive aliases with separate metadata, reject invalid
references, and preserve existing native fallback.
For this prototype, validate referenced lengths and
digests on the reader without mutating a borrowed roster.
This is a wire experiment, not shipped storage or a default
adoption recommendation.

Five focused and five race groups passed. The plain source
description actually failed at the cap; the prototype's
174,295-byte source response prepared all 200 exact lists
from one roster. That exposed a distinct limit: the ordinary
outgoing commit request still repeated those lists and
correctly refused the oversized 200-object envelope. The
existing narrower retry fit without a point write. The two
real CMake aliases did replicate end to end and retained
their own metadata. Treat this as source-wire evidence, not
a claim that every phase now fits or takes less CPU.

Apply this lab patch after MA2646, and do not adopt it on
its own without deciding the new optional wire contract.
