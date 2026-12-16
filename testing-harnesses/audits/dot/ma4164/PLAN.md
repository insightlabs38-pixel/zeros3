# MA4164: keep long-frame cost separate from sparse short heads

MA4146 tentative normal evidence makes sparse head storage worthwhile
in small known frames, but its general method selects a head table
for each bucket update, including the original dense path. Compare
that generic method to choosing dense vs small sparse update once
per advance and retaining original direct head lookup on the dense
leg. Controlling both the original dense and earlier bounded-ring
factors prevents an apparent improvement from a different capacity.
Use the same pinned actual Zstd frames, long/no-model and concatenation
controls. Simple open addressing only; do not layer the Go-map or
fold alternatives. Preserve exact match heads, inherited coding,
compressed bytes and decoded identity. This is a research test before
any clean sparse-head patch, not a decoder default or runtime claim.
