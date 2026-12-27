# DF220: OCI artifact graphs, and a registry with TLS, users and owners

Baseline research/next eaaea2a8 (DF216-DF219, engine 333791bd). Contributor slot 1; DF223 integrates, qualifies and publishes. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, Go 1.27.5, docker 29.10, oras 1.2.3, crane 0.20.3. Read: OCI image manifest, descriptor, layer, image layout and distribution 1.1
(referrers), DF174, DF198 and its receipts, section 16zn (owners), the engine's TLS path; perf-book not needed (the profile was decisive).
**Outcome: DF198's registry becomes an artifact graph store.** Signatures, SBOMs and other artifacts are found by the referrers API with their exact
descriptors, kept as long as their subject and removed with it; layouts carry them (byte for byte what oras writes) or one platform of an index;
`oci graph` walks it all with how each blob is held. The registry serves TLS with the engine's flags and server, asks for the store's credential, and can
be one owner's without telling that owner anything about others' content. A superseded layer is rebuilt once per host, not once per request.
No store format, feature, root kind or journal record is new; images version 2 is additive.

## What was built (zeros3.go, section 16zt and the owner map of 16zn)
1. **Referrers.** `subject`, `artifactType`, `annotations` of manifests and indexes are read and checked; `GET /v2/NAME/referrers/DIGEST[?artifactType=]`
   answers an index (never 404, `OCI-Filters-Applied`), `PUT` answers `OCI-Subject`. Edges follow from the immutable manifests alone, so DF198 registries answer too.
2. **Retention.** `prune` keeps untagged referrers of what stays, transitively; removing a manifest takes its untagged referrers (and theirs) and their blobs;
   a referrer of a manifest that never came stays (the specification allows it before its subject).
3. **Layouts.** `oci pull -referrers` writes referrers as untagged index.json entries with artifactType and annotations, as `oras cp -r` does;
   `oci push` takes a layout's untagged referrers of what it pushes or of what the repository has (a layout still needs one tagged image). `-platform OS/ARCH[/VARIANT]` names that manifest,
   keeps the index byte for byte beside it (annotation io.zeros3.index) and lists what is left out. `oci graph NAME:TAG`: JSON lines.
4. **TLS and users.** `oci serve -tls-cert -tls-key` with the engine's pair rule (`tlsPairError`), hardened server and stdlib TLS (`serveListener`);
   clients trust as for the engine (SSL_CERT_FILE, docker certs.d). `-auth`: HTTP Basic, the access key ID and secret key the registry signs with,
   compared in constant time. Non-loopback needs -auth and TLS, or -public as before. Plain loopback deployments are unchanged.
5. **One owner's registry.** `-owner` on every oci command; images GET/POST admitted below the owner's prefix for the owner's trees; `create=1` there claims
   the tree. Content moves by possession: version 2 adds chunk reads by digest, `lacks` offers and `upload`, and below a prefix all three and a commit's
   `missing` answer by what the owner has had (its tree as first seen, then what it sent), never by what the store holds (Store.ociScope).
6. **Rebuilt blobs kept.** A host with `-cache-mib` keeps a rebuilt blob as chunks/blobs/HEX under the same budget and eviction; one rebuild per digest
   at a time (others wait), continued if the asking client leaves; files proven before use; `verify` always rebuilds.

## Evidence (raw/lab.txt, raw/clients.txt, raw/rebuild-profile.txt; lab: zeros3_df220_lab_test.go, tag df220lab)
| superseded blob, Go toolchain corpora (64 MB tar) | DF198: wall s, CPU s | DF220: wall s, CPU s |
|---|---|---|
| src (text, 14.4 MB blob) first / again / resume at half | 0.80 / 0.80 / 0.74, 2.6-2.8 each | 0.92 / **0.02 / 0.02**, 3.0 / **0.03 / 0.02** |
| src two clients at once, cold | 1.39, 5.39 (2 rebuilds) | **0.86, 2.75 (1)** |
| pkg (binary holdout, 23.5 MB blob) first / again / resume | 1.29 / 1.25 / 1.17, 4.0-4.4 | 1.10 / **0.03 / 0.02**, 3.7 / **0.05 / 0.03** |
| pkg two clients at once, cold | 1.87, 7.31 (2) | **1.24, 4.22 (1)** |
- Interleaved A/B/A/B on one host; rounds 0 and 2, 1 and 3 agree within 10% (A/A). A first rebuild is unchanged: 16-21 MB/s on four cores, 69% of it DF174's model of
  Go's match finder, 3% SHA-256, nothing repeated inside one rebuild (profile). The avoidable work was across requests.
- Three releases of a two-platform image, each with a signature, an SBOM and its countersignature: 46.9 MB of blobs, a store of 45.4 MB after maintenance with
  the newest release kept twice (`-raw-releases 1`); referrers answer in 0.7-1.3 ms; a layout of one platform is 7.6 of 15.1 MB (8.1 with referrers);
  all with referrers into a second registry and out again: identical index.json and blobs; its verify rebuilt 2, bad 0.
- Clients: docker build/login/push/pull (same image ID), oras push/attach/discover/pull/cp -r and crane login/manifest/digest over TLS with -auth below an
  owner's prefix; a rival owner sees no tree; oras on a plain registry as before, which also takes the oras layout with its SBOM.

## Limits and negatives
- Basic credentials are the store's one key; failed logins are not throttled. An owner's registry is no access control beyond the prefix (DF184's model).
- Below a prefix, a chunk the owner removed still counts as had until the process ends; holds there end by their time; uploads are not compressed on the wire.
- Go 1.27's own compress/gzip at the default level gets no recipe within a tenth on these corpora, so such layers stay as they came (IDEAS 1).
- Referrers are listed in one page; pagination and the tag-schema fallback are not offered. No Docker manifest v2 artifacts (no subject there).
- Kept blobs cost disk on the pulling host within -cache-mib; a first rebuild costs the same; the kept file is fsynced before the last bytes leave.

## For DF223
- Taken: nothing new outside 16zt besides ownerOps entries and ociScope on Store. Routes: `/v2/NAME/referrers/DIGEST` (registry), images endpoint
  `chunk=`, `lacks=1`, `upload=1`; discovery `images` 2, also below an owner's prefix. Commands: `oci graph`, `oci pull -platform -referrers`,
  `oci serve -auth -tls-cert -tls-key`, `-owner` on all. Interfaces: `ociClient.referrers`, `pullLayout(..., *ociPull)`, `graph`, `orphans`, `ociKept`,
  `Store.ociHeld/ociOffer/ociChunks/ociCommitAs`, `tlsPairError`, `serveListener`, `ociKeepRebuilt` (lab switch).
- For DF223's supplementary item: retention of referrers is by manifest edges inside a registry tree; trees of DF221/DF222 that name images should use
  `referrers`/`ociClosure` (exact digests) rather than a second graph. An owner's registry is an ordinary owned tree for usage, checkpoints and archives.
- Supplementary dispositions: referrers with exact identity, traversal and retention: done. Native authentication and owner scoping: done (store credential;
  owner prefix with possession-based content). Superseded reconstruction: investigated; repeated rebuilds removed, single rebuild cost unchanged and mapped.
  TLS: done with the engine's flags, rule and server; qualified with docker, oras and crane; plaintext unchanged.
- Regenerate source map lines, producer sums and test costs (raw/tests.txt). **No gate was run**, by assignment.
