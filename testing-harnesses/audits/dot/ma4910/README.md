# MA4910: bounded native replication commit sizing

Standalone patch on the pristine DF123/124 owner; do not stack producer stamps. This removes only the throwaway pretransfer marshal when at least 1,024 canonical references are already validated. Metadata and preconditions are still encoded by the original typed JSON encoder. Zero/empty arrays, escaping, both sides of the exact cap, small windows, the original sender, signed commits, destination condition checks and fallback retain their original encoding or outcome. No wire/storage format changes.

[Wide probe](../ma4902/RESULTS.md): 169.257→143.182 MB allocated normally for a 4,302,883-byte commit envelope (5/5 paired allocation wins), timing mixed. [Mixed holdout](../ma4908/RESULTS.md): 6.760→6.010 MB ordinary, 4/5 allocation wins in both normal and race; both exact small controls stayed on the original path. This is an allocation patch, not a broad CPU or throughput claim.

Qualifications: integrity producer stamp from pristine, nine focused owner groups normally and under race (including signed/native, overlap and fallback, and restore), four selected retire-all groups, both Linux builds, and exact independently applied forward/inverse patches. The scope does not include the full upstream qualification suite. Keep unmerged and use the signed patch on this pin only without an independent port.
