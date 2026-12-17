# MA4614: ext4 geometry of packed versus individually repaired manifests
DF120 restores manifests as files, preserving existing readers when
a pack is missing. Measure what those files cost relative to storing
the same native manifest bytes in a real new pack. Separate tiny and
wide manifest controls, verify every record's exact SHA, count allocated
file blocks on ext4 and transient overlap. This is a scratch
representation experiment: no live repair publication or removal of
existing manifest paths is built.
