# MA3006 · Port verified binary export planning to DF92/93

MA2693 had a binary-row read path on an older owner. Recheck a
narrower version on integrated DF92/93 with the tested
early-dedup planner, still hashing every stored manifest on the
candidate path. For binary manifests, avoid decoding, encoding,
and then decoding the same textual chunk digests. Use the
existing complete binary decoder and read raw rows only after
validation and identity verification. For readable JSON retain
the bundle parser. The export writer and importer remain
untouched. Test both binary encodings, legacy JSON, loose and
packed storage, byte-identical full/delta export and source
owner race/rollback qualification before publishing a clean patch.
