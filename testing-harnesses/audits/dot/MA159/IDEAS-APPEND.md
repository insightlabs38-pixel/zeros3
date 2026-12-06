# Follow-ups

- The worker credit cap is currently per generation. Measure multiple
  concurrent SharedOpen requests and live bytes before introducing
  a global quota. Keep each proof independent.
- Ordinary guarded failures still run existing checkpoint-binding
  classification. Do not cache journal hashes or weakly rebind a
  checkpoint solely to improve recovery speed.
- Preserve the tiny and oversized exact fallback; per-page scratch
  is not a promise of no memory cost for rare 64 MiB-format pages.
