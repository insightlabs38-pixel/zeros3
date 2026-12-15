# MA3806: CAR range dispatch work and deferred index
CARv2 range replay constructs the derived index before it knows whether the
reply needs it. Both versions walk section lengths from the beginning even
with a reusable checked recipe. Price two independent changes: defer the
existing index builder until a range actually intersects it, and retain one
byte fence per 64 refs plus v1 payload size only for tables of at least 1024
refs. Charge fences to parsed-cache accounting. Producer, exact index bytes,
logical payload checks, and component read semantics stay unchanged.
Freeze mode before any lane. Run exact v1/v2 low/wide, header, near-tail
body, index-only and cross-boundary with controlled generated valid CARs,
cold parsed cache and repeated warm requests independent.
