# MA231 active: bounded offline page-slab activation

Use exact MA229 readers and the existing-page slab lab from LR150.
Only scratch pages move. Sync and read back each packed page, then
stage a full checksummed directory. Atomically publish and sync the
directory before retiring loose fallback copies. Never silently fall
back after a committed packed locator fails. Include the staged
second directory and new slab in measured coexistence peak.

Three native fixtures verified exact all-root content at every
stage. Actual peak over initial loose state: 266,240 B Git and
wide (one ≤256 KiB slab plus directory), 262,144 B stable.
Six interrupted process boundaries under an exclusive writer lock
passed with an independently reopened reader. The stale, unlocked
reader fails after unlink; production needs a format fence and
shared reader pin or offline exclusivity. Focused race pending.
