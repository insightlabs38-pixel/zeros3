# Reproduce MA209
Restore selected MA208 from ../RECENT_DF45.md. Check exact application of
patches/selected.patch with patch --fuzz=0. Alternatives use separate
engines from code/variants.py and code/direct_buffer.py; do not stack
alternatives. Compile with Go 1.27 and the pinned root store_test.go.
Copy MA208 code/legacy_test.go.txt as a native test helper. Copy MA209
code/*.go.txt to distinct *_test.go files. Compile one binary per
variant. Shell launchers map binary names on purpose; rebuild into a
disposable workspace, not the audit publication root.
- run_native.sh: place 128/1024/12000-object MA208 J1 fixtures under
  ma208/tmp/ext4 in the same scratch parent as ma209/tmp, or set the
  runner root explicitly. Digest covers each segment and exact descriptor.
- run_framed.sh: use a true ext4 ./ext4 scratch for the two valid
  framed-only cases. This calibrates serialization, not application state.
- run_pair.sh: seed three already-sealed templates with distinct tail
  lengths, clone once per invocation, and compare descriptor digest,
  bytes and exact payloads. Reproduce unpaired repeated mutation lanes
  with incremental_test.go.txt; their real put timestamps differ.
- Native qualification: use the root pinned tests with a read-only
  GIT_DIR and adequate scratch. See raw/qualification.tar.gz.
