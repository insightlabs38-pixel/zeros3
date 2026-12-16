# MA4326: explain no LIST runs on real archives, not just timing
Use exact physical offsets on the same pinned curl/nginx data and
ingest order as MA4318. Count hot sealed primaries, actual adjacent
record gaps, and groups allowed by the existing 64-entry window,
64 KiB read span and 128 KiB per-page surplus ceiling. Sweep gap
limits while retaining minimum four and logical caps. This reads
a locator, not payloads, so predicted bytes and calls are not
measured throughput. No change to current pack format or policy.
