# MA2581: don't keep a closed source descriptor's identity in directory sync

The DF86 window transfer reused one descriptor per worker; its
remembered path could outlive the handle after an unsuccessful
switch. Track an open file and its path as one state. Reporting
a failed source remains unchanged, and a surviving source must
be reopened normally when no valid handle remains. Go's nil
file ReadAt returns an error: this concern is an incorrect
per-file failure, not a process crash.

No new wire behavior, buffer growth, version policy, or holder
ordering. Check ordinary descriptor transitions and the existing
native signed window mutation and fallback suites. This
independent patch is pinned to the official DF86/87 close and
does not modify the active DF88 owner branch.

All four focused tests and both focused race tests passed.
Reusing a valid descriptor did not open it twice; after an
ordinary open failure the helper carried neither handle nor
path, and switching back to a readable file returned the exact
bytes. The existing native signed window was equivalent to
per-file mode, and mutation and fallback checks passed. This
qualifies the defensive guard, not the frequency of the old
failure in live workloads.
