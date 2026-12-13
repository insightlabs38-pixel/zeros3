# LR765: whole-proof group skew on actual release archives

OpenZFS's [scan tuning](https://github.com/openzfs/zfs/blob/master/man/man4/zfs.4)
separates estimated memory pressure from strict admission; Apple's
[ACOS at FAST '26](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
also independently checks object metadata/body integrity and physical
segments. Neither design justifies dropping ZeroS3's whole-object checks.

Build exact SHA-256 per-file CDC references for two releases of each
of CMake and curl, excluding healthy one-chunk shortcuts as Verify does.
Group objects connected by a shared digest. Compare retrospective and
prospective caps, and the distinct-digest revisit lower bound if a
too-large connected group were split by manifests. Repeat references
at 32–2048x to model retained identical versions, not additional
observed corpora; use stable input order, not simulated physical packs.
This counts references and theoretical cache misses, not RSS or time.

The two release pairs had 165 CMake and 65 curl multi-chunk
groups, largest 18/20 refs. The stock 262k cap does not bind
those native refs. Under 2,048 modeled copies per actual
member, the CMake retrospective peak was 266,240 vs exactly
262,144 prospective; curl tied. At an intentionally tight 256
and 32 copies, splitting large groups added 18/53 theoretical
distinct revisits (CMake/curl). Keep the prospective bound, but
do not split giant connected groups by default on this evidence.
