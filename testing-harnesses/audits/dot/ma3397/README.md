# MA3397: independently price signed server negotiation reserve and reply staging

MA3381 sealed exact DF103 compact output, but not a measured default.
On DF104/105 compare original, authenticated-body-bounded input reserve
only, direct compact output only, and both. A signed loopback test
uses actual populated CAS and identical request/response frames at
0/1/one-eighth/all missing. Full-cap ordinary, smaller exact race
control. Report whole-loopback allocation as client plus server
combined; do not infer public-network throughput from medians.

## Result
Ordinary full-cap and smaller race each matched all signed response
frames across 0, 1, 1/8 and all missing. Five rotating ordinary repeats,
per signed loopback negotiation (client and server combined):
- Warm/dense-present: stock 4.03 MB, bounded parse reserve 3.33 MB.
  Direct output alone is flat, as expected for an empty reply.
- All missing: stock 5.55 MB; reserve only 4.84 MB; direct reply
  only 5.08 MB; both 4.37 MB.
- At 512/4096 missing, combined 4.19→3.45 MB.
Wall medians depend on input and host order, no steady-state or
network timing claim. MA3408 ports only the existing two exact
edits without test controls.
