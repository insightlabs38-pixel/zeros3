# F47-I2 / DF141: stripe-order proof for multiwindow rooted pack protection
**Disposition:** promising measured reference, not a native patch. DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

The old F47 two-read verification observation is partly obsolete: native protEncode already combines exact sequential body proof, data output and initial parity stripe. When a column exceeds its bounded parity window, later stripes reread most remaining source bytes. For raw rooted packs the layout is authenticated by the existing index root and each raw record digest can be checked separately. Reference verifies all fixed header/record/index bytes against native regeneration and each contiguous raw payload through a per-column sequential hash; only records crossing column boundaries use a bounded temporary body (at most k−1 records), each verified as ordinary SHA-256 after exact complete coverage. Footer bytes compared to the initially read native footer. Stripe-order parity uses the unchanged native arithmetic and window bound, computes every slice digest, and emits every data/parity byte in order within its column. Nonrooted uses the original sequential proof to preserve the exact body SHA.

Actual native pack-builder fixtures: mixed real source and gzip bytes plus random tail, independent random raw control, and a compression-enabled nonrooted control. Two rooted packs ~84 MB each, compressed nonrooted 46 MB, 1207/1226/1207 native records, stock full native pack verify. Three protection geometries and four order-rotated pairs per geometry; compare every output column SHA-256 and every slice digest to stock. All 72 lanes passed exact.

| rooted family / k+m | source payload read stock→reference (MB) | median elapsed ms stock→ref |
|---|---:|---:|
| mixed 4+2 | 134.57→84.06 | 347→356 |
| mixed 8+2 | 101.02→84.06 | 260→349 |
| mixed 4+3 | 146.11→84.06 | 415→352 |
| random 4+2 | 134.42→83.99 | 314→284 |
| random 8+2 | 100.87→83.99 | 377→250 |
| random 4+3 | 145.95→83.99 | 398→354 |

Rooted read reduction 16.8–42.5%, independent of noisy runtime; actual read-at counts including layout/footer also recorded. Mixed wall is not repeatable universal gain. Explicit part table and crossing buffers increase allocated bytes approximately 0.7–1.2 MB; optimize before considering native integration. Nonrooted fallback reads the same source payload, with small extra layout scan in this reference; a native version must dispatch after the existing single layout read and leave nonrooted and one-window lanes unchanged.

Reproduction: exact owner alongside test, Go1.27, GOMAXPROCS=2; ZEROS3_BACKLOG_222_ROOT points to earlier ingress/volume corpus. Same input provenance as unit 218. `go test zeros3.go zeros3_backlog_prot222_test.go -run '^TestBacklogProt222RootedStripe$' -v`. Build/panel passed.

Next: compact implicit part traversal, high record-density and single-window controls, exact persisted native set publication and complete recovery, bounded hash work and independent focused proof/race tests. No new format, no weaker checksum, no skipped proof, no distributed availability claim.
