# DF198 held-out plan (written before any of this data was fetched; engine frozen at the commit that adds this file)

Development used dotnet/runtime 8.0.20-23, python 3.12.7-10 slim, coredns 1.11.1-1.12.0, redis 8.0 and 8.2 alpine, uv 0.9.0-1, node-exporter 1.9.1 and 1.10.2.
`code/life.py SET PORT`: releases are pushed one at a time to `inc` (CNCF distribution v3 with its S3 driver on the pin, `-maintenance all`) and to `new`
(`zeros3 oci serve`, defaults), then docker pulls the last two releases over 100 Mbit/s with 20 ms and 1 Gbit/s with 2 ms, holding the release before; the first release
cold on the slow link. `code/settled.sh`: both stores after an offline repack, and the pin's strongest exact form (`authority optimize -canonical -archive`).

| set | images (linux/amd64) | why |
|---|---|---|
| H1 node | docker.io library/node 22.12.0, 22.13.0, 22.14.0, 22.15.0 -bookworm-slim | many small files, base rebuilt each time |
| H2 azl | mcr azurelinux/base/core 3.0.20261116, 1120, 1128, 1207 | F56's best case, weekly rebuilds |
| H3 ingress | registry.k8s.io ingress-nginx/controller v1.11.2, v1.11.3, v1.11.4 | large Go and C++ programs, Alpine |
| H4 keycloak | quay.io keycloak/keycloak 26.0.5, 26.0.6, 26.0.7 | JARs inside of layers: content that is compressed already |
| H5 mixed, adverse | docker.io library/traefik v3.2.0, library/memcached 1.6.32-alpine, library/haproxy 3.1-alpine | no relation between the images |

If a tag cannot be had, the nearest later patch release takes its place, and the report says so.

Expected:
1. Every digest pulled is the publisher's (docker compares it), the image IDs of `plain` equal the originals', `oci verify` finds nothing bad and nothing absent.
2. Push: at most 1.5 times inc's wall. Conversion: at most 0.7 CPU-s per MB of layers.
3. Store as online maintenance leaves it, after the last release: H1 and H2 at most 0.8 of inc. H3 at most 1.0, H4 at most 1.3, H5 at most 2.2 (blobs of every newest release are kept twice).
4. Incremental pulls of `plain`: H1, H2 at most 0.4 of inc's bytes on the link, and at most 0.6 of its wall on the slow one. H3 at most 0.8 of the bytes. H4 at most 1.15.
5. `exact` on the slow link is never more than 1.15 times inc's wall; on the fast link never more than 1.25 times.
6. Cold pulls of `plain` on the slow link: at most 1.25 times inc's wall and bytes.
7. Recipes: at most 0.5% of the blob where Go up to 1.26 or zlib wrote it.
