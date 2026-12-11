# MA1219: held-out concurrent whole/range replay of the clean bundle patch

Use the exact MA1213 artifact, not another source variation. Prove an
occupied ahead budget returns the original path before dispatch on
a valid physical bundle. Then overlap signed whole and interior/prefix
reads against the same cold store, with 2 and 64 MiB memory caps and
a deliberately bounded loopback origin. Normal and race; exact bytes,
complete phases and shared verification, no throughput claim.
