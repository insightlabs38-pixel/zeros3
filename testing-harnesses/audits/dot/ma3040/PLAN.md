# MA3040 · Seal only shared-base typed verification

Extend standalone MA3033 with MA3035's now-confirmed base
reader. Keep incoming manifest parsing exactly as in MA3033
and do not include the held MA3037 variant. Pack handle is
private to the verified delta reader; every stored base
manifest and base chunk still undergoes the original proof.
Check independent full/changes-only restore, corrupt base,
pipeline order and EOF, race, producer closure, both
architectures and exact reapply.
