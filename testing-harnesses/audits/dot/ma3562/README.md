# MA3562: clean composition of bounded age and grouped expiry
Alternative to applying MA3552 or MA3536 separately. This is
the exact two changes with a single current producer stamp,
not a simulated timing claim. No new format or public API.

Five ordinary and four runtime race groups, exact forward
and reverse and Linux amd64/arm64 builds passed. Both v1 and
J2 expired exactly the oldest 128 of 147 uploads in eight
writes/syncs, and the same raw URL-signed remaining roster
was validated across reopen. Cancellation on first group sync
preserved and replayed precisely the oldest 16; retries
removed the next 128 and final three. Boundary timestamp,
foreign bucket, wrong prefix, recent rows, cheap existence
probe and cleared slice tail stay covered. MA3554 separately
measured physical block reclaim and whole-pass barrier count;
its elapsed-time result was mixed. This is not power-loss proof.
