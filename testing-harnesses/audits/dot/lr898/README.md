# LR898: Narrow burst savings survive a blocked compressed record

Use the original [curl 8.24.0 release](https://curl.se/download/)
and its SHA-pinned first 4 MiB of uncompressed tar bytes. Repack
with the supported 16 KiB restartable codec, keep manifests out
of chunk packs as in the engine's DF23 test, then tier and
actually offload. The selected record uses blocked codec 2
(37,507 stored bytes); not an incompressible control. The first
setup with manifest segments on retained its only pack locally
and is not included in the outcome.

| Shape and injected loopback delay | Stock / candidate / stock, origin KiB ordinary | Same, race |
|---|---:|---:|
| Concurrent same 4 KiB, 0 ms | 112 / 48 / 80 | 80 / 48 / 80 |
| Concurrent same 4 KiB, 8 ms | 80 / 48 / 80 | 80 / 48 / 80 |
| Serial same 4 KiB, either delay | 80 / 80 / 80 | 80 / 80 / 80 |

All 192 ordinary and 192 race signed replies had exact range
headers and bodies. This confirms a narrower wire shape on one
real compressed record and repeated burst, not a general
provider latency win. Serial real traffic took the same total
origin bytes. Do not promote a default based on this fixture;
[LR899](../lr899/README.md) shows why its prevalence needs
actual access evidence.

[Fixture receipt](raw/fixture.txt) · [Ordinary](raw/focus.log) ·
[Race](raw/race.log). Reproduce with `bash lr898/run.sh`.
