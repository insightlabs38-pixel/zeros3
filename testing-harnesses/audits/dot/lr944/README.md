# LR944: price timing separately from needless speculation

[Baleen, FAST '24](https://www.usenix.org/system/files/fast24-wong.pdf)
uses backend service time rather than optimizing a single miss counter.
Sections 3.1, 3.4 and 3.6 are relevant here: disk work combines a miss
event and transfer bytes; an episode makes admission benefits depend
on reuse; one prefetch policy did worse when applied to every miss.
Its model uses HDD service, flash writes and system-level telemetry,
not the same costs or timescales as ZeroS3 request-local remote reads.

Apply that distinction to the measured MA3830 false-tail case:
if the tail prediction is right, both tail policies merely shift
existing requests earlier. If wrong, unlimited tail adds 2 GETs
and 48 KiB, while the two-page budget adds 1 GET and 16 KiB in this
fixture. The latter still doubles total bytes on that false case.
With any false predictions, neither wins a GET-plus-transfer cost
metric; to justify it, separately prove foreground latency relief
at an actual origin RTT and demand lead time. The MA3830 fixture
settles speculation before its read, so it is a wire receipt, not
that overlap proof. Do not promote from elapsed noise.

The 360-cell hosted counterfactual compares the actual MA3830 bytes
and ordered origin requests under modeled service times, not measured
latency. At 10 ms fixed origin time, 2 ms speculative lead and 50%
correct predictions, the bounded tail policy changes stock modeled
15.64 ms / 32 KiB to 18.80 ms / 40 KiB with one slot, but 10.48 ms /
40 KiB with four slots. A false prediction is queued behind an
unneeded request in the one-slot case. At four slots, these idealized
independent requests do not contend for bandwidth; real shared links
must be tested rather than assuming that result carries over.
