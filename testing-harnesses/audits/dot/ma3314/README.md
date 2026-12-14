# MA3314: Exact prefix gating through the actual signed ingest path

Use the three full publisher-hash-matched OpenBSD installer
images and the original curl tar prefix. Always use valid
default pipeline selection, not a forced serial path.
The engine entered its pipeline once on each of 48 signed
PUT/GET pairs across ordinary/race; ETags, original content
and every chunk digest stayed exact.

Previously warm loopback store, median ordinary signed PUT
time after signing, three aligned rounds (ms):

| Input | Stock | Prefix gate | Stock control |
|---|---:|---:|---:|
| amd64 image | 11.26 | 11.03 | 11.41 |
| i386 image | 7.81 | 8.25 | 8.45 |
| arm64 image | 87.92 | 80.69 | 90.91 |
| curl tar prefix | 9.36 | 7.90 | 7.39 |

Every aligned padded-arm64 comparison favored the candidate
but stock varied; do not generalize to all image or archive
uploads. i386 and curl included slower paired cases. Hold
unconditional prefix search. MA3320 tries one bounded choice
per pipe buffer rather than charging every scanner phase.
No new boundary, persistent data, or default.

[Normal](raw/focus.log) · [Race](raw/race.log) · [Input checks](raw/image-inputs.jsonl)
