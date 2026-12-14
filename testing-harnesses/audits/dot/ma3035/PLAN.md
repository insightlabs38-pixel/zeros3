# MA3035 · Verify shared base manifest rows without round-tripping text

Changes-only delta verification/import reads shared manifests
from its base after checking the exact descriptor digest. The
reader still creates owned chunk strings just to append their
binary rows. Reuse the already qualified verified binary
bundle-plan path with a private pack handle. Every shared
manifest is still opened, hashed and validated; base chunk
readability and length checks are unchanged. Compare actual
delta verification with shared vs mostly unique manifests and
the full-bundle negative control; verify portable restore and
identical error/verification reports.
