# MA3419: optional early notification of completed durable followers
Sealed against DF104/105 owner `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
The executing leader still waits. A follower may receive its existing
result only after its entire submission is finished and durable.
Later independent submission failure or panic does not change that
earlier result. No durability barrier, bulk boundary or format change.

Nine ordinary groups (one static producer identity group), eight
runtime race groups, all 11 import process cuts in each lane,
Linux amd64/arm64 and exact forward/reverse all passed. Use as a
non-default option: [paced control](../ma3414/README.md) improved
p95 with an injected 2 ms flush; [burst control](../ma3410/README.md)
did not improve ordinary PUT p95. No general native-device speed claim.
