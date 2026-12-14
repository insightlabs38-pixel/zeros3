# MA3164 — whole local repair after the bounded file-transfer shortcut

LR865 found less CPU and fewer temporary Go allocations for a 12 MiB
local CopyN with a bare file descriptor, but identical ext4 blocks and
no remote proof. Compare an isolated change in the actual targeted
repair method: offer the bare descriptor only when there is no remote
body overlay. Keep the bound, file position, staged contents, atomic
publication and physical revalidation. Do not mix with lazy staging.

Use real versioned curl bytes in a large, locally built native pack.
Apply owned simulated header damage outside recorded intervals. Use
seven paired baseline/candidate/identical-baseline repairs with exact
restoration, fixed byte count, Sync and existing full proof. Warm-volume
only, no cold/WAN/physical space claim. If end-to-end CPU does not beat
the same-code control, hold this change even if copy-only CPU improved.
