# MA1681 | Qualified LIST allocation bundle including verified decompression

Pin: `6f3505b4ce112793e6ea6245bd2485b0f8933416` (source blob `4eda202b6796f965c3d532772ecff10648ae3a61`). Apply the complete patch to that source, or the incremental patch to the exact tested MA1680 source.

Preserves the bounded plain first-page reservation, private stored scratch, and compact/legacy decode allocation split. A separate request-owned output buffer now serves eligible compressed records. Both owned buffers cap at 64 KiB each; large or unrelated reads remain on the original path. Stored and decoded bytes never alias. Record selection, lengths, codec handling, authenticating hash, refetch fallback, timestamp parsing and manifest/error behavior remain intact.

18 focused tests and 17 race tests passed, both Linux architectures, and zero-fuzz exact replay on both patch inputs. Two native compressed-format stores proved separate buffers, compared exact timestamps and ran 146 independently signed concurrent GET/LIST checks per test run, in addition to the existing raw-format tests. Source seal refreshed; producer checksum table unchanged.

[MA1679](../MA1679/RESULT.md) isolates decoded scratch against an existing stored-buffer baseline. It cut allocated bytes ~69% compact / ~44% legacy in annotation-heavy compressed fixtures; do not add that percentage to separate raw results. No disk format, policy, or universal latency claim.
