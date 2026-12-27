# DF222: package sets, the exact inputs of builds without the internet, with locks as closures

Contributor slot 3 of DF220-DF223 (DF223 integrates, qualifies, publishes). Pin research/next eaaea2a8 (DF216-DF219 integrated, source f096e86d). Host: 4 vCPU, 15 GiB, Go 1.27.5, pip 24.0, uv. MB = 10^6 bytes.
Real data (public, redistributable; code/fetch.sh): a Go program over three releases of prometheus/client_golang, cobra and x/text (go.sum of 32-36 lines), and a Python job of requests, rich and numpy over two releases (uv's hashed requirements).

## What was missing (cost map on the pin)
- A tree can hold a GOMODCACHE or a wheelhouse as files, exactly. Nothing knew which **package version** a file is, checked the hash a lock holds (go.sum's h1, pip's `--hash`), or said which job needs which files.
  DF175 caches build **outputs**; DF198 holds container images; neither is an input closure.
- go and pip cannot sign S3 requests, so a tree's S3 names were of no use to them; the usual ways are a copied cache directory per job or a mirror directory (Athens, a shared GOMODCACHE): whatever was fetched, all of it, no record.

## What was built (zeros3.go 16zj7; OPERATIONS and PROTOCOL "Package sets")
1. **A set is a file tree whose generation is laid out as the clients read a directory**: `go/` is a GOPROXY directory, `pypi/simple/` a PEP 503 index (hashes, Requires-Python, PEP 658 metadata), plus
   `packages.json` (members, files with SHA-256, Go h1, locks, sources, parents, **root**) and `zeros3/statement.json`, an in-toto Statement v1 (unsigned) of the files and locks. No store feature, root kind or record is new.
2. **Identity**: a member is (go module path | normalized project, version). A build reads each new file: SHA-256, h1 of zip and go.mod recomputed, module paths, a wheel's METADATA against its name. **A version's bytes never change**: other bytes are refused.
3. **Closure**: every lock (go.sum, or requirements with `==` and `--hash`) must find every file it names with that hash, or nothing is committed and the missing files are listed. Markers the set lacks are "conditional". No solving.
4. `packages build` from GOMODCACHE, proxy layouts, wheelhouses, trees or sets (`-only-locked`, `-prune`, `-remove`, `-unlock`, `-plan`); from a tree, files that the base names by the same extents are not read.
   `export -lock` (that closure as a set of its own: own root, parent `selected`, checked as written), `serve` (GOPROXY `/go/`, `/simple/` HTML and PEP 691 JSON, `/files/`; a byte that differs from the head stops the download before the file's last bytes), `verify`, `check DIR` (no store), `diff`, `show`.

## Measured (code/lab.py, raw/lab.jsonl; one store per arm, same host; consumers offline with proxies refused; final engine but for serve's address check)
| three generations of the jobs' inputs | package set | mirror dir | hard-linked snapshots | a copy per job |
|---|---|---|---|---|
| retained after g1 / g2 / g3, MB on disk | 33.2 / **90.0** / **90.5** | 34.2 / 104.4 / 104.9 | 34.2 / 104.8 / 105.8 | 34.2 / 107.4 / 162.4 |
| to a host with the previous generation, MB (bundle -base / rsync) | 32.3 / **56.0** / **0.38** | 33.4 / 70.0 / 0.46 | | |
| g3's job, a usable directory: MB, s | **53.5** (its closure), 0.16-0.17 | 103.8 (all), 0.03-0.09 | | |
- **The set keeps 13% less than a mirror**: closures only (`-only-locked` skipped 8 files and left `go get`'s lookups out), and unchanged zip members are the same compressed bytes, which chunks share (numpy 2.2.0 + 2.2.1 wheels: 32.2 MB, stored 24.2).
- **Consumers are no faster**: go build from an export 4.2-4.6 s, from the mirror 4.2-4.6, from serve 4.0-4.8 (compiling dominates); pip install 2.8-2.9 / 2.7-3.0 / 2.7-3.0 s. serve is ready in 0.01 s. Every arm built and installed every round.
- Builds: g1 33 MB from directories 0.57 s, 1.0 CPU-s (zips inflated for h1); g2 0.79 s; g3 (3 new files) 0.07 s. Through trees (`tree sync` 0.23-0.50 s, then build): g3 read **3** files, 46 known by extents, same root as from directories.
  An unchanged rebuild from a directory reads 49 files for their digests and commits nothing (0.07 s). `verify` at the destination 0.36 s; repack gained 0.5 MB.
- **Costs**: an export checks every byte, 5x the time of `cp -r` for half the bytes. A rebuild from a host directory reads everything for its digest (a tree source does not). The head is one JSON file rewritten each generation (0.08-0.23 MB written here).

## Tests (raw/tests.txt)
TestDF222{Closure,Histories,Python,Tampered,Server}, FuzzDF222Lock and 14 selected existing tests: 20 pass in normal and retire-all; race and 60 s fuzz clean (one fuzz finding fixed). The go command writes go.sum from a file
proxy of the fixtures and builds through serve and through an export; Histories checks that a fresh build of each generation's export has its root.

## Limits
- Not checked, and said so in the head and statement: signatures, the Go checksum database (use GOSUMDB=off with a complete go.sum, or let go reach sum.golang.org), that anything builds, reproducibility. Markers are not evaluated.
- Python versions match by text (case, leading v), not PEP 440 equivalence; source distributions get no PEP 658 metadata; yanking is not represented. `serve` has no users (loopback unless `-public`).

## For DF223 (integration interfaces)
- Store: `PackagesBuild(ctx, PackagesBuild) (*PackagesBuilt, error)`, `PackagesVerify`, `PackagesShow`, `PackagesDiff`, `PackagesExport(ctx, tree, gen, lock, w, started)`, `PackagesCheck(ctx, dir)`; `psSelect` makes a lock's closure a set;
  `psServerFor(cfg, tree, gen, lock)` serves any generation through its S3 names. Errors: `errPackages` (409 PackageSetConflict), `errNoSuchPackageSet` (404).
- A set is an ordinary tree generation: captures, bundles, owners, retention and archives carry it; a capture of a set plus OCI images (DF220) and action results (DF221) is the natural recovery unit.
