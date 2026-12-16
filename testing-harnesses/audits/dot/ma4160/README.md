# MA4160: clean bounded Zstd history/window reservation

Apply only `candidate-bounded-complete-zstd-history.patch` to pristine
DF110/111 `aad58753eed8bee18da5e77d9fccb7a55d18a853` (engine
`f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e`). Do not stack producer stamps.

- Scope: cap one complete frame's modeled history and position ring by its
  independently available actual coverage. Generic restart retains legacy
  geometry. No sparse match heads, adapter dispatch or format changes.
- Native RocksDB SST has three modeled frames, each 2.5–5.2 KiB decoded.
  Position rings are 16–32 KiB each; historic sizing used 2MiB each. Dense
  match heads are unchanged here.
- cURL/nginx official Zstd short, long, multi-block, concatenated and
  explicit/no-model controls exactly match source bytes and decoded plaintext.
  Genuine translated and raw-fallback seeks match all 33 ranges, under
  ordinary and race. 4 normal / 3 race groups; amd64 and arm64 Linux builds;
  verified forward reproduction and inverse.
- MA4140/MA4144 separate held controls measured the memory effect.
  This patch is not the entire 3MB prototype and does not claim fleet timing.
