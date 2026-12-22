# DF130 state

- Status: ACTIVE. Contributor slot 3 of group DF128/DF129/DF130/DF131. DF131 integrates, qualifies and publishes.
- Owner token: df130-796d235040fe. Lease expires 2026-12-22T12:44:28Z (renewed by non-forced STATE commits).
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED,
  both leases released), engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Cost map: PUT >= 1 MiB is ~6 CPU ms/MB, 42-44% SHA-256 in four passes (object, chunk, pack body, staged re-read), 24% MD5.
- In the engine: (1) staged packs are proven after the fsync by a 128-bit GMAC per record instead of a second SHA-256; (2) all-raw
  packs and sealed segments of new stores are named by their index (footer version 3, feature packroot1); (3) pipeline from
  1 MiB; (4) a large upload ends in a small pack, not up to 8 MiB of loose chunks; (5) an import that creates its store
  starts it at the segment level, so it lands in packs. Existing stores are never raised (DF90).
- Dev screens (code/wbench, code/impbench.py): 1M c4 +18%, 71M +16-32%, import 121 to 59 MB allocated. Held-out set not fetched yet.
- Negative: objects of 1-4 MiB through segments (no gain, small PUT latency doubles).
- Remaining: DF130 tests (rooted format, damage, compatibility, created store), repack -pack-format 3, docs, retire-all runs,
  race, frozen-engine dev and held-out A/B, README, DF130_READY.
