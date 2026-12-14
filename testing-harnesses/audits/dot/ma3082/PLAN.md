# MA3082 · Signed concurrency at an explicitly small namespace cache

MA3080 had fewer logical page reads with fewer shards in every measured
1 MiB lane, but did not measure shard lock contention. Build a real
namespace with signed-readable small objects and physical pages. At the
same 1 MiB total charge, compare stock 16 shards, 4/2/1 shard alternatives,
and unchanged A/A. Exercise warm HEAD and LIST rounds at 1 and 12 clients,
with clustered and strided working sets defined from real first-page keys.
Keep exact results, count checked page reads separately, and report
capacity/lock tradeoffs instead of extrapolating to the 32 MiB default.
