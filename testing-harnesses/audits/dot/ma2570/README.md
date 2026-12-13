# MA2570: isolate lifetime cancellation across concurrent local Store handles

Read only against the official close and the DF88 owner's section-1
preview at d393d9458c (exact engine blob 9ef84a7b...). A same-process
writer and shared reader attach to the same remote client by path.
The candidate now cancels that client's admitted reads after a grace
period, while the prior one closed the idle sockets/disk cache but
did not cancel the request context. Does closing the first local
handle interrupt a second handle's admitted signed cached range?

Use a controlled HTTP transport gate only for the first real range
and a deliberately short grace. Compare with the old engine using
the same fixture and exact physical byte expectations. Reopen the
remote lookup and verify actual live reader object bytes afterward.
This is a functional lifecycle test, not a prediction of how often
a real operation exceeds five seconds or of a false verification
or data loss. No publication to the owner branch.

All three stock trials let the second handle's already-started
cached range finish exactly after closing the writer. All three
DF88 preview trials canceled the gated request, and the read
returned context canceled. The still-open reader then obtained a
fresh remote client and ordinary GetObject responses matched byte
for byte in both arms. This proves a lifetime/availability
regression at the internal cached-range entry point in this preview.
It does not prove data loss, a failure at the normal five-second
frequency, or a problem in the official DF86/87 close.

Stock engine: 537af41e4a1f5121cfc9756e4c127202643f7f05.
DF88 section-1 engine: 9ef84a7b3e0ca25f9eb5aa320801fe421fd05a52.
The official compare patch is provided for byte-exact reconstruction;
no new fix or changes to the owner branch are included.
