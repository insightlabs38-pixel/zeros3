# MA2866 — Applied directory-scan candidate with small and clutter controls

MA2858's combined filter/sort and reservation improved the directory
scan on 4,096 real V2 files, but does not imply store startup benefit.
Compare identical read-only full opens on 16 files and on 4,096 files
with 0 or 16,384 unrelated entries. Keep the original sorting and
reservation shape below 256 hot entries; all warm/cold directory
handling remains unchanged. Verify exact full pack bytes, same signed
read replies and full reconstruction. Need this evidence before a
standalone reusable patch.
