# MA1639: skip an unused background wait in multipart completion

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Standalone patch](df78-no-wait-extra-checksum.patch).

A checksum such as full-object CRC32C needs another hasher fed
the full body. DF78 already ignores its background SHA state in
that case. Keep the prefix hold, but do not wait for the worker
whose result will not be consumed. SHA-256 and no-extra-hasher
completion still take the existing wait-and-reuse path.
The worker still retires at a part boundary; all checks, digests,
durability and replay semantics remain unchanged.

[MA1636](../MA1636/RESULT.md) verified the ordering effect with a
controlled background worker gate, not a production latency claim.
The production test uses signed full-object CRC32C and SHA-256 as
well as a no-extra-checksum control, matches canonical manifests,
and reads past a part seam after reopen.

Five focused and four race tests passed, including the 9 exact
signed reopened ranges per mode. Both Linux builds, zero-fuzz
application and an unchanged producer checksum table passed.
