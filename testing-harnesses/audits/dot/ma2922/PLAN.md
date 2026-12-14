# MA2922 · Inventory read handles retained by sealed authority groups

Read-only group initialization opens one file handle per group and
normally retains it until index reset or Store.Close. Measure the
descriptor slope before considering any caching policy. Use a test
store with a deliberately tiny group target to produce many valid
native groups from actual small named objects on ext4; do not change
process limits or simulate handle exhaustion. Preserve regular
startup, corruption checks, locks and point reads.

Measure only matched store paths in /proc/self/fd for each open
and across multiple reader handles, controlled by the existing
soft limit. Verify signed 4 KiB-or-short exact ranges across the
native sequence spread and that every handle is released at close.
The geometry is a resource-slope fixture, not deployment throughput
or a proposal to decrease the native group target.
