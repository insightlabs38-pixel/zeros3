# MA2914 · Active-group stat wrapper helps small signed range reads

32,256 timed responses matched exact object ranges. Stock and
variants kept the same stat count on each route (512 per batch for
pinned one/wide, 1,024 for authority-miss controls). The public
SyscallConn.Control variant was 6.4% lower paired CPU and 5.6%
lower wall on one-piece pins (6/7), near parity on wide pins
(4/7), and about 2% slower on miss controls (1/7 wins).
The raw Fd arm showed a larger one-piece gain but a wider-object
regression signal. Do not select the raw shortcut.

No syscall, lifetime lock or file-size/error check was dropped.
The same native ext4 group remained active. Preserve the staged
Fstat test, not a default change. [MA2918](../ma2918/PLAN.md)
checks the lifetime-safe method on independent small-heavy and
balanced traces with serial and concurrent clients.
