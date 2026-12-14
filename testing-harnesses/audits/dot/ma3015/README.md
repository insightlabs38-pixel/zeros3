# MA3015 · Standalone sparse-only changes delta optimization

Apply [sealed-df9293-sparse-delta-shared-list.patch](sealed-df9293-sparse-delta-shared-list.patch)
at DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`.
Changes-only export at or below one eighth of target manifest references
does not retain the shared manifest slice it discards. It
still compares all overlapping manifest IDs and hashes.
Dense export and all import paths retain the previous behavior.
No disk or wire-format changes.

MA3012 saved 1.75 MB per sparse/unchanged export and had exact
54 exports; dense remained at parity. That's an allocation
result, not a broad CPU claim.
All 10 normal and race groups passed, including six threshold
cases, full/packed/delta restore, canonical export and writer
failure. Exact reapply, unchanged producer closure and both
Linux builds passed. Standalone; not included in MA3013.
