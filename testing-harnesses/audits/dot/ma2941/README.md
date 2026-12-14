# MA2941 · Qualified scratch for same-tier Repack verification

Use existing per-worker scratch in the two same-tier loops that
discard checked payloads: the preflight surviving-copy proof and
post-publish replacement proof. Still read and verify every record
through the same functions, in the same result order. Tier
placement and byte ownership on encoder paths are unchanged.
Scratch is scoped to proof workers; the patch adds no persistent
cache, new format, or skipped validation.

The standalone original-DF91 patch passed nine focused groups
normally and under race, Linux amd64/arm64 and producer checks.
Each native pass exercised actual raw and blocked repacks with
signed72, duplicate fallback, verified-raw carry, sorted locality
and the existing replacement failure controls.

[MA2934](../ma2934/README.md) is the separate native paired
benchmark: 18.4% less total allocated bytes on raw and 14.1% less
blocked, exact output. Do not infer peak heap or a universal wall
speedup. Do not stack unmerged source stamps. Replay with
`bash ma2941/run.sh`.
