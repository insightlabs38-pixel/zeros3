# MA2904 · Signed holdout for the pin decoder changes

Check whether the MA2898 parser-level improvements survive the real
HTTP path. Use a fresh ext4 grouped store, small one-piece pins, several
larger pins using the runtime's own content-defined chunks, and
non-authority control objects. Read shifted 4 KiB ranges through the
signed handler, count calls to actual record decode, compare both
arms in interleaved seven-pair blocks. Verify bytes, request status
and the pin widths; report in-process CPU/wall and allocator bytes,
not remote throughput or cold media. No production default in this
stage. Separate a parser-only integration candidate from a material
whole-route win.
