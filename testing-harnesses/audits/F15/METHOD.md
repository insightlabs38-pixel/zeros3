# F15 method

## Panel (`code/fetch_panel.py`, `raw/inputs_manifest.tsv`)
Public, version-pinned inputs, every wire file checked against its registry digest (npm sha512 integrity,
PyPI sha256, a pinned Hugging Face sha256); a seeded random control. Kinds: C = collection of objects, V =
versions of one object, S = single object. Nothing proprietary; the panel itself is not committed (rebuilt from
the manifest).

| family | split | kind | objects | bytes | source |
|---|---|---|---:|---:|---|
| jsonA | dev | C | 567 | 6,811,533 | caniuse-db `features-json/*.json` |
| npmA | dev | C | 2,489 (2,121 distinct) | 13,205,186 | 19 npm packages, all files |
| binA | dev | C | 20 | 23,346,112 | 16 CPython wheels, extension modules |
| ts-js | dev | V | 4 | 36,150,615 | `typescript.js` 5.6.3-5.9.3 |
| esb-elf | dev | V | 4 | 40,788,576 | esbuild linux-x64 binary 0.24.0-0.25.0 |
| bert | dev | S | 1 | 17,756,393 | bert-tiny `pytorch_model.bin` (float weights) |
| tgz | dev | C | 5 | 1,797,628 | npm tarballs (already compressed) |
| rnd | dev | S | 1 | 4,194,304 | seeded random |
| npmB, jsonB, binB, can-json, rollup-node | holdout | C,C,C,V,V | 1,024 / 1,452 / 28 / 4 / 4 | 149,806,360 total | see HOLDOUT.md |

Holdout inputs were fetched with the panel and not read by any experiment until the freeze in HOLDOUT.md
was committed (4c8b0ac, amendment 9f5cdf0).

## Contracts and charging
Every number is absolute bytes. A "total" always includes every byte a reader needs that is not the payload:
- Engine stores: `st_blocks*512` of the whole store directory (minus the disposable plan cache), and the byte
  size of cold pack files; receipts are the production commands' own output.
- LZRC research contracts (`code/zeros3_f15_prime_test.go`, engine coder called in-process): records are the
  distinct CDC chunks the engine would store (CDC v1 16/64/256 KiB, deduplicated by SHA-256), coded in the
  engine's blocked layout (36-byte header + 36 bytes per 64 KiB block, block stored raw when it does not
  shrink, record kept raw unless it saves 1/16); plus one stored copy of any dictionary (the engine stores
  two; the patch accounting charges both). Every block is decoded and compared in the same run.
- `group:G` contracts: consecutive records joined into solid units of at least G bytes (a reader must decode
  from the unit start). `read_amp` = mean bytes decoded per byte requested over all records.
- CLIB (`code/zeros3_f15_clib_test.go`): a standalone codec with three serialized files (library, records,
  index); totals are library stored bytes + record bytes + block tables + record headers + index. A separate
  fresh process decodes from only those files, checks every object's SHA-256, does 200 random single-block
  reads and damages the files (byte flips, truncation) to confirm refusal.
- External controls (`code/controls.py`, zstandard 0.23.0, brotli 1.1.0, pyppmd 1.1.1, Python lzma): `obj` each
  distinct object alone, `blk64` independent 64 KiB blocks, `dict` zstd-19 64 KiB blocks with a trained
  dictionary of 32 KiB / 112 KiB / 1 MiB charged once, `cond` (V) each version coded with the previous as
  prefix, `solid` all objects as one stream. Controls show what a well-known coder reaches under the same access
  contract; they are not proposals.

## Engine path measured
`TestF15Build` (`code/zeros3_f15_lanes_test.go`) builds a store per family and lane through the engine's own
write path (`cdc` lane: CDC chunks + manifests; `def-archive` lane: the DF delta lane for versioned data). The
cold move is the production one: `tier init -tier cold`, `tier policy set -scope current|history -tier cold`,
`tier rebalance -apply`, then `verify` (`code/cold_rebalance.sh`). Base binary: `go build` at e8e86c5.

## Decision rules
Each question's reversal evidence was written in RECONCILIATION.md before its experiment; holdout acceptance
rules were frozen in HOLDOUT.md before any holdout byte was read. Dev results that came after a freeze are
labelled post-holdout. Timing numbers come from a shared 4-vCPU machine with other jobs running and are
reported as indications only; no claim rests on them.

## Verification standards
Every coded block in every research contract is decoded and compared in the same run; CLIB decodes in a
separate process; every engine store is verified with `verify` (and base-binary `verify -deep` on patched
stores). The engine patch has unit tests with a mutation check and a targeted suite run; the root suite was not
run (see FINDINGS.tsv and patches/README.md).
