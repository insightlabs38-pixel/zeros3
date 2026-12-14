# MA3243: Use already captured roots for scoped CLI Stats counters

On a shared-open, stable CLI Store only, derive historical and active
multipart scalar counters during the existing validated reachability
traversal. Do not resnapshot those maps solely to sum counts/sizes.
Reports still validate all manifests, journal frames and chunk refs.
Include old/empty uploads, replaced parts, retained versions and
bucket/prefix/key controls; compare whole Stats and mean allocation
with a duplicate stock arm. Keep mutable-owner Stats unchanged and
do not require MA3242's separate current-root capture change.
