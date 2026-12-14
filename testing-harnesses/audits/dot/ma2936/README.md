# MA2936 · Validate sealed zero-current victims without row allocation

The MA2932 shortcut still allocated a typed scan row for every
frame after its CRC check. A stricter sequential proof uses the
same parser and checks every CRC, exact frame-byte total, seal and
footer without constructing rows. Any incomplete proof falls back
to the normal parser. It never applies to a live or unsealed victim.

| Native ext4 scope | Paired allocation | Paired CPU | Paired wall |
|---|---:|---:|---:|
| Repeated history | 0.466× (7/7 lower) | 0.382× (6/7) | 0.555× (6/7) |
| Same history plus 4,096 unrelated live records | 0.855× (7/7) | 0.794× (6/7) | 0.870× (6/7) |

The prior no-lookup-only arm saved no allocation and was mixed
with unrelated live data. These are whole authority compaction
calls on the chosen fixtures, not whole Repack and not fewer
physical read bytes. Reports, actual tombs, tree bytes and
360 signed survivor responses matched. MA2943 gates a clean
version with a stricter stock fallback and no lab switches.
Reproduce with `bash ma2936/run.sh`.
