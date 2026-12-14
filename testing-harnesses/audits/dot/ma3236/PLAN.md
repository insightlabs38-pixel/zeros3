# MA3236: Remove duplicate namespace materialization in CLI Stats

The current Stats entry point materializes all current object rows
only to construct a set of bucket names; it then adds the real bucket
registry and later performs the same full, validated namespace scan
for reachability. Test reading bucket count/presence directly under
the store mutex, leaving the reachability scan and every data/checksum
proof unchanged. The real CLI uses a shared-open stable namespace.
Prove exact complete Stats reports including empty buckets, scopes,
history and incomplete uploads. Prove late on-disk page damage still
returns a corruption cause and no partial report. Then measure full
Stats, not just removing work from a helper. No default yet.
