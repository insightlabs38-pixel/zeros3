# Authority staging: loose, segment, and existing pack sink

**Held strong native policy opportunity**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Successor233.

The existing authPieceSink(size) selects native pack or loose paths. Compare the complete stage and flush of each of three existing sinks with exact same native piece boundaries and piece identity. Actual source delta, actual gzip literal envelope, and four ranges from real compressed filesystem image (not synthetic random pieces), three rotated fresh stores per lane. Each piece hashed and read byte-for-byte on current native Store and after reopen. Source/literal fully decoded against exact original bytes. No record publication, migration or repair change.

| Stream | Median ms loose / segment / size-selected pack | Files loose / segment / pack |
|---|---:|---:|
| Source delta 42KiB | 4.72 / 6.78 / 5.95 (loose) | 10/8/10 |
| 128KiB | 5.63 / 8.42 / 19.18 (loose) | 9/8/9 |
| 512KiB | 16.61 / 8.53 / 5.41 | 21/8/6 |
| 2MiB | 44.45 / 12.01 / 7.11 | 69/8/6 |
| Literal envelope 8.34MB | 133.98 / 25.12 / 22.15 | 262/8/6 |
| 16MiB | 298.50 / 49.88 / 32.90 | 517/8/6 |

Pack stage allocated 2.00MB vs segments12.87MB on literal, and2.26MB vs21.63MB on raw16MiB. Regular file allocation near equal across large lanes (packed16MiB +0.24% vs loose), no material settled space win. All exact warm and reopened read timings recorded separately (logical read, not OS cold cache). Existing selection already chooses loose for small streams; timing variance illustrates the need for conservative size admission. The pack path is substantively stronger for large components than adding a new segment policy.

Next qualify a selective native migration use of existing pack path for large in-memory XD blobs; preserve existing resource controls, context/error semantics, authority publication and replay/recovery verification, no changes to repair/import or proof. No native default until actual committed authority lifecycle evidence.
