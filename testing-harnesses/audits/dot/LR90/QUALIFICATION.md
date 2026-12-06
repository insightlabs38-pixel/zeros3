# Qualification

- Every tested directory in baseline and all three variants produced the
  same exact row keys, classes, cap-limited byte aliases and miss decisions.
  Covered both sides of mask boundaries, zero-length entries, and bad header,
  metadata and truncation checks.
- Original, stride 1 and stride 8 each passed six native tests including
  310 exact returned spans, full raw/blocked/LZRC loopback, and concurrent
  install/eviction. Native raw/DEFLATE fixture had identical 37,704 sidecar
  bytes and 4,557,616 loopback GET bytes in all observed runs.
- Stride 8 also passed ten race-qualified cases, package vet and standalone build; patched
  source exactly reproduced from MA149. No WAN or broad production RSS tests.
- The first native harness mistook a verified block-covering reply for the
  requested 4 KiB slice; baseline failed too. Checking returned base and
  coverage fixed the fixture, not the engine. Older private tests also had
  to use a row-count accessor when switching away from materialized rows.
- The large-buffer fallback is retained in code; no multi-GiB allocation
  was attempted. The same-loop row patch is a lookup-only laboratory control.
