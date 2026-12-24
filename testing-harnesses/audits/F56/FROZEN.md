# F56 frozen held-out plan (written before any held-out byte was fetched)

Pin research/next d1a28c22c (engine ca04c184). Candidate: local branch f56-cand = 0001 decoded views (9de87e0aa) +
0002 seek points and kept index (5362be260); patches are exported from these commits unchanged.

## Held-out families (named here, fetched after this commit)
- h-cli: mcr.microsoft.com/azure-cli 2.93.0, 2.94.0, 2.94.1 (linux/amd64 of the default tags). Python on Azure Linux:
  many small files, another builder than the development set.
- h-base: mcr.microsoft.com/azurelinux/base/core 3.0.20261116, 3.0.20261120, 3.0.20261128, 3.0.20261207: weekly
  rebuilds of a base image.
- h-mc: Go module caches of github.com/cli/cli/v2 v2.60.0, v2.61.0, v2.62.0, v2.63.0 made by code/modcache.sh (GNU tar
  and gzip, fresh mtimes per run, as a CI cache), wrapped as one-layer images by code/mk_layout.py.
- Controls: c-zstd (one h-base layer recompressed by `zstd -19` into a tar+zstd image): views must refuse it (415) and
  nothing else may change; c-cross (the newest h-base image pulled incrementally by a client that holds the newest
  development dotnet image: no family relation, only incidental shared files).
Development families, measured before this plan: dev-rt (mcr dotnet/runtime 8.0.20-23 bookworm-slim) and dev-mc
(module caches of prometheus/node_exporter v1.8.0, 1.8.1, 1.8.2, 1.9.0).

## Procedure (code/family.sh, identical for every family)
push each image in order to the pin with the serving default and online maintenance, quiet period, read-back,
verify -deep; an offline `authority optimize -apply -canonical` + gc + repack + gc on a copy, verify -deep; then on
both stores, with the candidate binary: pull lane (newest image, cold round + 3 interleaved warm rounds, then 24
seeded file reads + the largest file per layer) and incpull lane (client holding image N-1, pulling N; also N-2 to N-1).
Every fetched byte is compared with the layout (blob digest, DiffID, file bytes). One host, sequential runs.

## Hypotheses and scoring (medians of the warm rounds; cold round reported beside them)
- H1 unpacking pull, canonical store: decoded view wall <= 1/3 and server CPU <= 1/5 of the compressed GET
  (re-deflated) + client inflate, wire <= 2.6x. CDC store: decoded wall within 0.7-1.3x of gz.
- H2 file reads: p50 <= 10 ms on both stores (CDC store after its first seek build), every read exact.
- H3 incremental pull: where >= 50% of file bytes repeat between releases, inc wire <= 0.6x of the gz blobs it would
  otherwise fetch, DiffID proven; where files change wholesale (dev-rt), no gain is expected.
- H4 retained storage: the serving default never selects a canonical form for rebuilt layers; offline canonical
  <= 0.6x of the serving-default store where >= 50% of file bytes repeat.
Models, labelled as such: inc wire if responses were gzip -1; per-file gzip -6 of the fetched files (what a
zstd:chunked or eStargz pull of re-encoded blobs with other digests would fetch); SOCI-style spans (code/soci_model.py).

## Addendum, before the held-out inputs (harness correction found on the development set)
`zeros3 repack` without -apply is a dry run, so the first development canonical stores kept partly dead packs. Every
offline arm now runs gc -apply, repack -apply -max-live-percent 100, gc -apply. Two arms are added, same procedure:
"settled" (the pin store fully repacked, nothing else: the fair byte baseline for the offline arms) and "archive"
(-canonical -archive -profile archive: the strongest existing exact storage, no read-cost gates). The pull and incpull
lanes run on pin, canon and archive. The development set is measured again with this procedure. Hypotheses unchanged;
H4 is scored against "settled" as well as the online pin store.

## Addendum 2, before the held-out inputs (candidate)
The development CI caches showed the incremental pull spending 8.4 of 8.4 MB on the skeleton (tar headers and zero
padding). 0002 now keeps the index compressed and sends the index and skeleton with Content-Encoding: gzip to clients
that accept it; the pull and incpull clients accept it and count the compressed bytes. Candidate is now 0001 9de87e0aa
+ 0002 c2087ec70 (binary sha256 3d793a4e8d9d...). The development lanes are run again with it; held-out data is fetched
after this commit.
