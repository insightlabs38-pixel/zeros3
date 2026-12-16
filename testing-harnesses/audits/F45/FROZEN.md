# F45 frozen plan

Written before any held-out byte was fetched and before any scored run. Everything measured before this commit is dev
exploration (raw/dev/) and is labelled so in the README. Results produced after this commit that this file does not
name are post-freeze and are labelled post-freeze.

## Engines (all Go standard library; production pin research/next 19eb389ce)

- pin: 19eb389ce plus the lab test file only (code/zeros3_f45lab_test.go.txt, tag f45lab).
- mid: pin + patches/01-canon-materialize-packs.patch (decoded canonical streams written into compressed hot packs).
- proto: mid + patches/02-zlepage-exact-zlib-splice.patch (exact zlib/gzip re-encoder for levels 1-9, HDF5/NetCDF4
  and zlib-object splice pages, store feature "zlepage", transfer fence).

## Arms (code/scored.sh, serial, arm order rotated per family, one fresh store per arm)

| arm | engine | policy | rewrite charge |
|---|---|---|---|
| P0 | pin | default | production |
| P1, P1b | pin | strong | production (P1b is the A/A repeat) |
| Z1 | proto | strong | production |
| P1a, M1a, Z1a | pin, mid, proto | strong | F45_MW=1e-9 (ablation: the END state a planner without the one-time rewrite charge reaches; modelled policy, not a production setting) |

## Families

Dev (seen): d-viirs (4 daily NetCDF4 L3 granules, deflate L4 + shuffle), d-nwm (8 Zarr v3 snapshots), v-l1, v-l6ns,
v-l9f, v-contig, v-mixed, v-append (history of one key), v-z2zlib, v-z3gz, v-rand (high-entropy control).

Held-out (untouched until after this commit; pinned revisions):
- h-wrf: huggingface CEMAC/netcdf_test_files rev 23e8c44fc8734075d8c5032c374a2da77ff34cf7, files
  wrfout_d01_2017-04-19_000000 and wrfout_d01_2017-04-19_010000.nc, as a two-version history of one key and as files.
- h-chirts: huggingface CGIAR-CDH/chirts-era5-daily rev 5aa00a498fe6127dff344325853d0d027b9e4a2f,
  chirts-era5-daily.zarr: root, Tmax and Tmin zarr.json and chunks c/{0..3}/4/10 of Tmax and Tmin (nearest existing
  chunk index if one is missing), as a tree.

## Scoring (per family and arm)

Physical allocation (du) after online convergence and after offline compact; optimizer CPU and wall; peak RSS;
records applied; read p50/p90/max and CPU per class (edge, r4k, rep, serial, r64k, r1m, conc4, whole), cold and warm;
exactness of every read and verify -deep. Allocation differences below the A/A spread (P1 vs P1b) are reported as no
change.

## Hypotheses

- H1 exactness: the re-encoder reproduces at least 99% of the deflate chunks of libhdf5/netCDF zlib files, at the
  level they were written; it refuses (keeps raw) the rest. Falsified by any inexact read or a lower rate.
- H2 production economics: under the production rewrite charge Z1 adopts little or nothing; Z1 allocation within 1% of
  P1 on every HDF5 family.
- H3 END state: Z1a allocation after compact at least 5% below P1a on level-1 HDF5 (v-l1), 0 to 3% below on level 4
  to 6 (d-viirs, v-l6ns, h-wrf), no gain on level 9 (v-l9f) or the random control, and no more than 0.5% overhead on
  v-rand and v-contig.
- H4 online convergence: with patch 01, online allocation within 2% of after-compact allocation in every arm that
  applies a canonical stream (M1a, Z1a); the pin can exceed it by a large factor where it applies one.
- H5 read cost: Z1a whole-read CPU at least 5x P1a on adopted HDF5 objects; r4k p50 within 3x P1a.
- H6 Zarr small objects: gains no larger than 2% on v-z2zlib, v-z3gz, d-nwm and h-chirts in any arm.
- H7 history: daily L3 granules share under 2% through CDC (P1 vs logical); v-append shares the appended prefix.
- H8 fence: a proto store holding zlepage pages refuses to open in a pin build and refuses transfer to a pin peer;
  pin stores open and read in proto.
- H9 value ceiling: the value-level ceiling (zstd-19, shuffled; dev ceilings in raw/dev/ceil-viirs.jsonl) sits at
  least 10% below the stored bytes, and the exact container path recovers less than a quarter of that gap.

## Decision rule

zlepage is recommended for production only if H1 holds, Z1a beats P1a by at least 3% after compact on held-out
HDF5, H5 holds and the fence holds; otherwise it is ranked as an opt-in research path. Patch 01 is recommended if
H4 holds and every read and verify is exact.
