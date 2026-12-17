# MA4824: real signed bounded snapshot show encoding

Actual local HTTP/TLS, with legacy and paged snapshots over a
verified manifest. Fifty-four signed samples in each lane, plus
separate tests for early reader close and subsequent TLS replies.
The candidate emitted exact application bytes, and declared
length behavior matched in the measured HTTP cases. Empty and
64-row inventories kept their stock path; 24,000-row responses
used the guarded writer. The original snapshot decode, validation
and portable identity were not changed.

For the 6.29 MB signed 24,000-row reply, ordinary combined
client/server heap allocations fell from 76.89→37.38 MB
(legacy) and 86.85→47.33 MB (paged). Race fell by about
31.2 MB per reply in both layouts. Each wide allocation
comparison beat both controls in 3/3 rounds. Ordinary time
won 3/3 against both controls in each layout; race time was
mixed (0/3 legacy, 1/3 paged). Not a blanket latency, remote
bandwidth, peak RSS or storage-size claim. Server/client metrics
here are totals in one local process, not independent profiles.

This is an experimental signed witness, not a production stamp.
MA4828 separately stages wide-only clean qualification including
real H2/TLS and bounded write shape.
