# MA3302: Standalone lazy remote planners, original wait guard

Apply the [optional patch](sealed-df9798-lazy-remote-original-barrier.patch)
to DF97/98 close `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`.
The [inverse](reverse-df9798-lazy-remote-original-barrier.patch)
restores the original bytes. Do not stack producer stamps.

Read-ahead uses an initialized client's window or the existing
default, without starting a client just to choose a size. Fetch
paths still initialize a cold remote when needed. Verify checks
for an existing client only within its original no-stub guard.
There is no new wait in the no-stub regime; a real peer still
must drain its admitted background epoch before returning.

Seven focused groups passed ordinary/race, including distinct
held-fill barriers with and without registered stubs, exact signed
local and cold peer reads, warm adaptive window, producer identity
and offloaded pack/Verify controls. Both Linux architectures built.
Stamped engine: `482c59d7e3a6552a1cb946c9f64d2cff413a635b`.

[MA3297](../ma3297/README.md) measures unnecessary config probes,
not provider bandwidth or throughput. [MA3300](../ma3300/README.md)
is the broader held alternative, not the reusable patch.
