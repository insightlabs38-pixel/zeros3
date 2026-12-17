# First composed race attempt

The composed producer compiled and passed all fifteen focused ordinary
groups. Its first race compile built a test executable in temporary
storage but could not copy it to the workspace destination: the
copy reported "no space left on device" at 10:04:50 UTC, with about
11 MiB available. No test or race proof was recorded from that attempt.

Queue recovery uses the validated ordinary and producer receipts.
The launcher now handles workspace reserve between lanes and uses
the verified alternate-output mechanism for an actual copy failure.
Other light or hosted stages continue while this lane waits. Only
rebuildable cache and already-verified copies are eligible for reclamation;
the production store's actual free-space behavior is unchanged.

The retry used a verified alternate executable destination for the
race build. Future reserve checks target the ext4 test-store volume,
not the temporary module's tmpfs. No previously checked ordinary
groups were repeated to obtain the missing lane.
