# MA2624: extend negotiated generation checks to native point sync

MA2618 measured both ordinary native point paths replace a
concurrent metadata-only current version whose content ETag
did not change. The older version remains in history. On
version-capable peers only, use a compact signed descriptor to
capture both ETag and generation, then check both at publication.
Ensure standalone sync, ordinary/authority replicate, and
legacy tests remain exact. Ordinary HTTP HEAD and S3 ETag/
If-Match behavior do not change. This is an audit add-on to
the sealed correctness bundle; no automatic integration.

Seven focused and seven race groups passed. Both signed
point operations now rejected the same-ETag metadata race
and retained the writer's newer metadata with exactly two
versions. Clean writes, large reuse, legacy authority and
normal conflict controls remained exact. This only compares
manifest IDs, not publication sequences: a restore that
reuses the manifest ID is a separate open holdout, and
this version-only patch is not recommended as a general
publication-token replacement.
