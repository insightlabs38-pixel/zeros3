# MA2906 · Confirmed repeated zero-gain physical authority rewrites

Closed DF91, ext4, 24,000 true small authority pins, 1 MiB native
group target. Two groups each held 1,048,608 live frame bytes and
a 404,005-byte seal. The stock 75% test includes the seal in its
denominator and treated both entirely live groups as mostly stale.

Three successive maintenance calls with no writes copied 2,097,216
record-frame bytes **each** and replaced the two groups every time.
The reported reclaimed bytes were gross removed group bytes, not
net disk savings: actual ext4 allocated bytes stayed 3,117,056.
The narrow guard did not write or replace either group. Three idle
calls left the group hash and allocated blocks untouched.

After normal retirement of 90%, both arms still compacted three
groups, copied exactly 230,400 bytes, and reduced actual allocations
4,870,144→385,024, with identical output group trees. All 192 signed
ranges matched across trials. [MA2908](../ma2908/PLAN.md) begins
the separate clean patch qualification; no broad threshold change.

Reproduce with `bash ma2906/run.sh`; standalone canonical-seed
accounting with `python3 ma2906/check-seed.py PATH_TO_GROUPS`.
