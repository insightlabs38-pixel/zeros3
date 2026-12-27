# DF223: a release as one capsule: sources, modules, build cache, program and image, kept, exported and checked

Integrator of DF220-DF223 (integration and gates: last sections). Baseline research/next eaaea2a8 (DF216-DF219, engine 333791bd). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, docker 29.10 (containerd store). Used: DF174, 175, 179, 198, 207, 219 and the current source; the OCI image-layout and descriptor
specifications, Bazel's remote-cache page, SLSA provenance v1 and the in-toto statement v1 as contracts, not certifications. perf-book was not consulted.

## What was missing (cost map on the pin)
- A capture (DF179) or capsule (DF219) could hold a registry's tree or a go cache, but only as files: nothing said which images, which closure, which actions, or whether all of it was there.
- **Restoring a registry gave no OCI layout**: converted layers are uncompressed files beside recipes (DF198), which no tool but zeros3 reads. Exact blobs came only from `oci serve`/`pull`, online.
- Nothing recorded what was made of what, and nothing told a recorded claim from a checked one.

## What was built (zeros3.go 16zj8; OPERATIONS "Releases")
`zeros3 release` is `zeros3 experiment`: the same capsule (record, holds, diff, restore). No root format, store feature, route or record version is new.
1. **Role `image`**: a registry's tree or a plain OCI layout. Meaning: the references of index.json and the closure of their manifests by digest, size, media type (MEMBER.blobs). Blobs kept as they came
   are verified by their file's digest, recipe blobs are rebuilt and compared with their digest (`show -verify`, `check`, `export`). A missing blob refuses the part; non-distributable layers are listed.
2. **Role `gocache`**: actions to outputs and sizes (MEMBER.actions), not the times of use; an action without its output refuses the part.
2a. **Roles `packages` (a DF222 set, by its root) and `actions` (a DF221 cache: results without execution metadata, their closures)**, added at integration (below).
3. **`from=`/`builder=`**: recorded, never proven. Checked beside it per material: `contained` when the image's layers hold the material's files byte for byte, otherwise `recorded`.
4. **`export -layout DIR`** (from a store or from archives): each image as an OCI image layout with exact blobs (and `io.containerd.image.name`), a GOCACHE, files; experiment.json with the lists,
   exported.json, provenance.intoto.jsonl (SLSA v1 predicate per part with materials, **not signed**). `check DIR` verifies an exported image by its meaning; a restored registry by rebuilding.
5. Holds are the capsule's: `oci`'s own retention (`-keep 1`) and tree deletion pass over or refuse what a release names.

## Lab (code/make_project.sh, code/lab.sh, raw/lab.txt; one run, wall s)
gron v0.7.1 (upstream, 5 modules) built with -trimpath, then one edit (its version string); images FROM distroless static by docker build and docker save; GOCACHE after each build;
the modules as a DF222 package set (`packages build -only-locked -lock app=go.sum`). Final run on the integrated engine (before owner scoping, which the lab does not use).
| | here | ordinary mirror (copies, hard links across releases, sha256sum) |
|---|---|---|
| release 1: 124 MB in 5 members (cache 96 MB, 1443 files) | create 0.21 s; store settled (repack) 35.2 MB | 0.33 s; 116.8 MB, tar.gz -1 42.8 MB |
| release 2 (one edit) | take 0.20 s; +1.9 MB settled | 0.55 s; +18.6 MB, tar.gz of both 55.7 MB (+12.9) |
| diff 1 to 2 | mods same; cache 826 kept, 5 added; image 19 blobs kept, 6 added | - |
| verify | `show -verify` cold 0.50 s; `check` of the export 0.26 s | sha256sum -c 0.17 s (no meaning, no closure) |
| usable for docker/go | export -layout 1.3-1.8 s (recipe blobs rebuilt); docker load 0.27 s | copy back 0.17 s |
| a second store from capsule 1 | archive 0.55 s, 40.8 MB; import 0.57 s; `oci pull` 0.28 s | - |
- `code/relcheck.py` (Python, no zeros3) derives every part's identities from the export alone, closure and actions included, and agrees with experiment.json.
- `docker load` of the export: image IDs equal the published index digests (v1 a63f89a9, v2 9c316495). `go build` offline from the exported modules (GOPROXY=file://) and cache: 0.39-0.48 s against 9.3 s
  with an empty cache, and **the program equals the capsule's byte for byte** (so does the cold build). The image's layer holds the program (`contained`); the program's materials are `recorded`.
- The registry moved on (v1 removed, `-keep 1`): generations 9 and 13 stayed because capsules 1 and 2 name them; `tree delete` answered in use with the capsule. Capsule 1 verified afterwards.
- A pull from a store restored from capsule 1's archive gave all 19 blobs byte-equal to the published ones.
- **Measured negatives:** the plain mirror recovers faster (a copy, 0.17 s) than an export that rebuilds recipe blobs (1.3-1.8 s); unsettled, the store is no smaller than the mirror (119 MB):
  the gain is settled compression and sharing across releases. Rebuilding is DF198's 10-40 MB/s.

## Proof (raw/tests.txt)
`TestDF223Release|Layout|Refused|Server`, `TestDF223Group{Packages,OwnerRegistry,Actions,Owners}`, `FuzzDF223Graph` (60 s), race on the release, layout, server and group tests: references, closure counts and bytes, recipe vs stored, provenance contained / not contained / refused materials,
diff counts, retention and deletion of the registry, export blob bytes, damaged and missing exported blobs, a damaged recipe in a restore, records by S3 names.

## Limits
- zstd layers are not read for `contained` (`unchecked`); containment is by file content, not by path. Provenance is not signed and proves no build.
- `export -layout` needs a store or archives (not `-endpoint`); a capsule takes the head of each tree, as captures do.

## Integration of DF220, DF221 and DF222
All three were READY on the common pin eaaea2a8 with released leases: DF220 686f7295 (candidate 3d09b357), DF221 c2cc09a0 (ba91fd07), DF222 c00cdc14 (58790c5b);
every commit by insightlabs38-pixel. Merged; all three heads are ancestors; each keeps its own report.
- **Allocations.** Sections 16zf2 (DF221), 16zj7 (DF222), **16zj8 (DF223, was 16zj7: DF222 had taken it)**; DF220 extends 16zt and 16zn. Routes `/_zeros3/v1/actions`,
  `/_zeros3/v1/packages[/show|verify|diff|export]`, `/v2/NAME/referrers/DIGEST`; discovery `actions` 1, `packages` 1, `images` 2. Commands `actions`, `packages`, `release`.
  **No store feature, root version, journal record or archive feature is new.**
- **Conflicts resolved.** Two sections at one place twice (taken apart), the discovery line of PROTOCOL (all four; `actions` was missing in the docs), `ociPlatformDesc` defined
  by DF220 and DF223 alike (DF220's kept; `ociDesc.Platform` now carries platforms), OPERATIONS sections side by side.
- **Releases over the peers' work.** `image` takes the registry's own closure (`ociClosure`, which `rm` and `prune` use) and must find exactly it; DF220's referrers are references
  with subject and artifact type, kept by the capsule, exported as untagged entries (TestDF223GroupOwnerRegistry). `packages` is a DF222 set by its root, checked as `packages verify`
  does, exported as its GOPROXY directory, which `packages check` accepts (TestDF223GroupPackages). `actions` is a DF221 cache: each result without its execution metadata, its closure by
  DF221's `actClosure`; another worker's result is `layout`, a lost blob refuses the part (TestDF223GroupActions).
- **Supplementary DF223 (one ownership, retention and recovery): one concrete discrepancy found and fixed.** Below an owner's prefix only the registry was served (DF220); action caches
  and package sets were not, so an owner's release could name a registry but no cache or set of its own. Now both are served there as the registry is: made there they are the owner's,
  another owner gets nothing, a set is built only from the owner's trees, and a cache commit finds only content the owner has had, by DF220's map of possession (`actCommitAs`, `ociHeld`).
  TestDF223GroupOwners (the owner's cache, set and a release of both; a rival refused; a store chunk "missing" to the owner). Retention was already one path: every interface's `keep`
  goes through `FileTreeRetain`, which passes over what captures and capsules name; deletions refuse held generations. Recovery: each is a tree; a registry served from a store restored
  from a capsule's archive gave every blob byte-equal (lab), sets and caches verify from exports. Left: DF175's gocache route is still not served below an owner's prefix.
- Source map (three rows), producer source and the costs of the group's 31 new tests were made once from the combined tree (no entry changed).
- Owner's supplementary items: **DF220's** referrers with exact identity, traversal and retention; native authentication and owner scoping; superseded reconstruction (repeated
  rebuilds removed, one rebuild's cost unchanged and profiled); TLS with the engine's flags and server, qualified with docker, oras, crane: done as DF220 reports, its tests pass on the
  combined tree. **DF223's**: above.

## Gates (raw/gate.txt): authority clean; fast's one failure fixed and rerun
Frozen candidate 82ee840a, engine ac32978f; the commit after it holds only STATE, the receipt and this report.
- `scripts/validate.sh fast` (once, on 9b506151, same engine): **exit 1**, 249 s; 3256 selected, 2963 pass, 292 skip, **1 failing: TestProbe**. The probe refuses any discovery text with "pack" in it;
  DF222's new discovery key `packages` contains it. Introduced by this group's integration, not a baseline failure. **Fixed in the test (82ee840a):** the probe sets that one key aside and still
  refuses any "pack" or "tier" field. The engine did not change, so only TestProbe was invalidated: rerun on 82ee840a, pass. fast was not run again.
- `scripts/validate.sh authority` (once, on 82ee840a): **exit 0, 1079 s**; 3722 selected, 3440 pass, 282 skip; natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips. TestProbe passed there.
  TestDF159Groups, the pin's carried fast failure, passed in this group's fast and authority.
- Costs of the group's 31 new tests were added, no entry changed: 306 of the 3256 that fast selects have none (9.4%, limit 10%). Not run: race lanes beyond the named tests, root-qualify, qualify.
