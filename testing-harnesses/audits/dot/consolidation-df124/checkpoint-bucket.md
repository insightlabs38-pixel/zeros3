# Bucket-only journal debt

Native commit `43e9fdb0ee2824236e4d8905440bd1ed123add00`. The multipart fix exposed a second call-site gap: durable bucket construction and deletion change checkpoint metadata without changing overlay rows. Successful create/delete now share the byte-only wake after updating memory. Idempotent create, refusal to delete a nonempty bucket, threshold, journal bytes, and durability ordering are unchanged.

The incumbent left 1,385 B (create) and 1,343 B (delete) beyond the older checkpoint in two independent lowered-floor tests. Both candidate mutations covered the journal end; independently replaying the journal and adopting the published generation matched the live state in both cases. These are forced trigger controls, not production-floor throughput or file-size measurements. The existing real 16 MiB multipart test continued to pass.

Thirteen focused groups twice, seven race groups, repeated ext4 bucket and multipart maintenance scope under race, six existing checkpoint cuts, source map and producer verification, and both Linux builds passed. The ext4 maintenance controls include failure/retry and reopen under v1 and j2. Combined qualification is pending the next major audit checkpoint.

[Test output](checkpoint-bucket.log) · [Cumulative patch](df124-consolidation.patch) · [Independent full replay](replay.log)
