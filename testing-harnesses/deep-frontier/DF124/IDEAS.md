# DF124 ideas (beyond the mission, not done)
- Honor `Retry-After` on 503/429 from ZeroS3 ingest admission instead of fixed full-jitter backoff (needs DF123's
  server to send it; measure under real overload first).
- `serve`: bind the listener before store open, so a busy port fails in ~1 ms instead of after open (15-70 ms
  measured) and "listening" is logged only once the socket exists. Small win; server-owned (DF123 area).
- Reconcile a lost reply for restore, witnessed/session commits and authority imports the way v1 commits now are:
  each has a descriptor or `unchanged` answer that could settle the outcome without resending.
