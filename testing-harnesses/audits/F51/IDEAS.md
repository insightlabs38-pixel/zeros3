# F51 ideas (beyond this audit's assignment; leads, not held work)

- **Owner-affine segments at ingest.** 0003 regroups offline, reading the store once (154 MB held out). Writing each owner's
  small objects into its own open segment would give owner-pure packs from the start; it changes segment rotation and
  group commit (DF56), so it needs its own cost study (fsyncs and open segments per active owner).
- **Online owner groups.** Maintenance repack carries records through the live graph, not an observed scan; giving it
  `groupOf` needs owners in the graph (one int per digest) and a policy for which packs to regroup within a pass budget.
- **Incremental standalone index for per-PUT quotas.** A per-owner digest set updated on publish and prune would make a
  standalone quota exact at admission (no TTL overshoot); memory is about 40 B per (chunk, owner) pair.
- **Owner-scoped similarity.** Authority bodies of one owner may be deltas on another owner's content (charged correctly as
  shared, TestF51OwnerUsageAuthorityClosures), so retiring the base owner frees nothing for those bases. A policy that keeps
  bases within an owner or a declared sharing group would keep retirement clean; no held-out store here had authority bodies.
- **One retire command.** Retiring an owner is five commands today (delete keys and buckets, prune each bucket, delete its
  snapshots, regroup, gc); a planned `retire` with a dry run would report the exclusive bytes it frees before acting.
