# LR898: Actual compressible release bytes as a remote range holdout

MA3284 and MA3286 used deterministic random payload in real offloaded
packs. A compressible pack may cover small and full-chunk requests
with the same fetched pages, erasing the wire benefit. Use a pinned
four-MiB prefix of the original curl 8.24.0 release tar (before gzip),
store it as an ordinary object, repack using the supported 16 KiB
restartable record codec, keep manifests out of chunk packs as in
TestDF23RemoteSpanBlocked, tier and offload the actual pack,
record the selected record codec and compare exact signed same-range
and serial runs, with and without delayed verified-span admission.
Include zero/delayed loopback origin and duplicate stock controls.
Do not infer production provider latency or change defaults.
