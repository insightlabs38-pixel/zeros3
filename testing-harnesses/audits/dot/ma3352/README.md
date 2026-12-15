# MA3352: DF103 pure journal scan borrows resident bytes

Standalone DF103 engine `794476ebc2f5822baa5a2fe0fe294236a8dcb7d8`.
Only callback-free, non-retaining scans borrow a payload that
is already fully in the read buffer. Callback, keep, boundary
and unterminated reads continue through the incumbent copy path.
CRC, sequence, damage and reopen semantics remain unchanged.

Six ordinary/race groups passed. The new test matched four
physical journal extents (complete, two truncated and damaged)
against callback and keep controls, including an apply-stop
signal. Producer identity, exact inverse and both Linux
architectures also passed.

[LR906](../lr906/README.md) measured the pure scan improvement
on the previous owner. No current whole-store reopen claim.
