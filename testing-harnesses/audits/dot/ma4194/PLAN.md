# MA4194: clean sparse Zstd match heads with bounded dense fallback

Only after MA4178 proves genuine complete/restart bytes in ordinary/race,
qualify its fixed 16-probe mode. This is one pristine DF110/111 patch
containing the independently qualified MA4160 ring/history scope plus
bounded heads; do not stack it over MA4160's producer stamp. Only for
known complete frames ≤384KiB, and only if sparse head storage is at most
half the dense table. Preserve chain and hash, and migrate once if
the insertion probe bound is reached. Force fallback internally using
ordinary writer plaintext, verify exact head/chain links, full byte replay,
frame boundary behavior, exact inverse and both Linux build receipts.
