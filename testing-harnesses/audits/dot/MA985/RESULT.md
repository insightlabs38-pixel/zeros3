# MA985: a qualified SQLite-only patch on integrated DF65/DF66

On `097a411a83bf7e7a323ddc16d3c9f05e929b0b40` (engine `ad201b7b62de76304dc5e85d80a3d9c9cb400a08`), compose only the 16 KiB-gated async staging (MA974) and immutable roster alias (MA980). ZIP, prefetch, large/wide streaming, and the persistent format remain unchanged.

32 signed SQLite ranges, two native whole checks, a 4,096-page direct native control, and late producer-error visibility checks passed under race. Producer identity, DF64 descriptor, zero-fuzz reapplication, amd64 and arm64 builds passed. Patch SHA-256: ae7d6ef77b5090cf0321f377389d04501c4fd1555dbd15dce6fe9f7362cabea8.

This is the selective SQLite handoff, not a new performance or full-suite claim. MA975/979 measure the buffer mechanism independently and MA976 measures the residual large-roster allocation. No files were written to any development ref.
