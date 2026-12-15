# MA4088: remove kind-8 range output materializations without changing reads

Separately return a sole fully covering operation's owned output
without outer concatenation, and let aligned whole-element intersections
fill their exact subrange of the reserved output rather than a temporary
plaintext slice. Keep work reservation, source/read geometry and
unaligned edge behavior. Two-level materialization is independent of
window width. Check real BF16 slice bytes in four copy/planes/XOR/mixed
shapes, zero and unaligned requests, narrow/scattered and wide reads,
rotation, exact source and charged work under normal/race. This is a
direct reader/fixture experiment, not a signed or device-I/O claim.
