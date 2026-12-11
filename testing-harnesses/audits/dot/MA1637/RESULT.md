# MA1637: qualify the DF78 multipart read workspace

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Standalone patch](df78-assembly-read-workspace.patch).

The DF78 assembler's parallel slots each have private workspace.
The inline reader and serial prefix work each keep only one.
A slot is not reissued until its consumer finishes with the
payload. Pack verification and refetch, digest checks and sizes
are unchanged. The exact-size loose read falls back to the existing
full-file path when it cannot use the workspace. Plain CAS readers
and the small-object segment path do not receive this workspace.

[MA1635](../MA1635/RESULT.md) found the large allocation savings on
current DF78, including a reopen that could not use prefix state.
Those figures are cumulative allocations, not peak retention.
This patch only concerns workspace ownership and read reuse;
the digest-string batching experiment is not included.

Five focused and four race tests passed, including the five
signed completion/range lanes, independent canonical ingest,
verified prefix lifecycle, and paged journal reopen. Both Linux
builds and zero-fuzz application passed; producer checksums
unchanged and source seal regenerated.
