# MA4462: account for overlap in adaptive wire reads
On the higher-delay fixture, add remote-end logging of accepted response
body lengths and their inclusive Range starts. Compute unique union and
overlapping bytes for 1 vs 4 MiB adaptive floors. Preserve the genuine
signed inputs and exact output checks. Server-accepted bytes can exceed
client-counted bytes on cancellation; record both, no added size of
private identifiers, no bypass of signature validation. This is a small
attribution test, not a new policy.
