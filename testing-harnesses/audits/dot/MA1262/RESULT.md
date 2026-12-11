# MA1262: bounded copy handoff separates caller close from source release

The 64 KiB candidate owns one scratch slab per attempt; one producer
reads it, and one consumer copies before the producer can reuse it.
A Close can wake blocked consumer Read without releasing the still
blocked ReaderAt source. Signal Drained only after the producer exits.

Eight repeated native race runs passed both tests: controlled
close-before-source-release and exact SHA over empty, short,
exact-size and crossing lengths with four consumer read sizes.
This is an ownership primitive, not proof that a Go HTTP transport
always calls Close promptly, nor that native disk I/O can be
interrupted. No engine or retry integration.
