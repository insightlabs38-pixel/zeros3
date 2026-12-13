# LR744: measure an exact projection at the directory batch boundary

[SkySync (FAST 2026), §§3–5](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf)
shows the value of using storage metadata where it means exactly the same
thing at a different layer. [XLL (NSDI 2026), §§2–4](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
removes a different kind of cross-layer duplication: logging the same data
twice across consensus and local storage. Neither proposes this protocol
change. The local transfer question is whether directory mode's destination
lookup can convey an ETag without forwarding material it never uses. Source
sync and equivalent-replica decisions still require full descriptors.

Extract stock wire types from exact b51. Compare generic JSON envelopes,
release chunk rosters at eight wide object identities, and 512 one-chunk
objects with and without half the destinations absent. The projected
response carries exact protocol, addressing, version and ETag and is
explicitly marked. All 36 tested results matched ETags and absences:
193→114 KB for small, 119→80 KB with half absent, and 162→1.8 KB and
495→1.8 KB for two wide lanes. These are JSON response lengths only.
Timing/allocation logs are codec upper-bound controls; the stock-side
digest loop uses a simple reference implementation, not the native decoder.
Do not infer network time, backend cost or rollout safety. MA2516 tests the
native path; preserved invariants include the same lookup and preconditions,
old peers returning full descriptors, signed requests and exact restoration.
