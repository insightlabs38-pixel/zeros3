# DF217: Zarr arrays as generations of a file tree, with shards, versions and multiscale levels

Contributor slot 2 to DF219, which integrates and runs the gates. Pin research/next 3d9d7c5f (DF212-DF215, engine 57fb5ab3). MB = 10^6 bytes.
Host: 4 vCPU, Go 1.27.5, loopback, one server per run. Used: Zarr v3 core, sharding_indexed and crc32c specifications, RFC 8878 (zstd),
OME-NGFF 0.5 multiscales, zarr-python 3.5 and TensorStore as producers and readers, DF172 (kerchunk views) and the tree sections 16za/16zi.

## What was missing
- The store could hold a Zarr store as objects or a tree, and DF172 can show HDF5/NetCDF as kerchunk references, but nothing knew what
  the files mean: no element reads, no edit of a box, no re-layout, no comparison of versions by content, no levels of a pyramid.
- Written by zarr-python as objects, a 10x10 correction rewrites whole shards, and a change of shard shape rewrites every byte.

## What was built (zeros3.go section 16zz3; OPERATIONS "Arrays", ARCHITECTURE, PROTOCOL "Array endpoints", STATUS)
1. **An array collection is a file tree whose files are a Zarr hierarchy.** One generation is one version of every array; readers of Zarr
   read it at `s3://tree-ID-GEN/` with ranges. Retention, bundles, archives, transfers and owners are the tree's. No store feature, root kind or record.
2. **Two identities.** Raw: the tree's chunks. Logical: the elements inside the array, C order, little endian, bit for bit (NaN payloads, -0,
   hex fills). `array diff` says which chunks differ in elements and which only in bytes; `array check -digest` equals numpy's `sha256(tobytes())`.
3. **Understood subset**, decoded and written: bool, ints, uints, float16-64, complex, raw rN; regular grid; both key encodings; bytes, transpose,
   gzip, zstd, crc32c, sharding_indexed (nested too). Anything else is kept byte for byte, listed with the reason, and refused for reads and writes.
4. **Changes as one generation** under the tree's writer: `write` a box (or `-fill`), `define`, `layout` (shards in or out, other shape of
   shard, chunk or array, other codecs), `pyramid`, `rm`. A chunk that becomes all fill is removed, as Zarr's writers do.
5. **Shard files cut at inner chunks.** The tree's content cuts follow inner chunk and index boundaries, so a shard rewritten for one inner chunk
   stores that chunk and the index; a re-layout that keeps the inner chunk copies their bytes and stores only indexes.
6. **Levels** (OME-NGFF 0.5): stride, or mean with a stated order (floats summed in float64 in C order, first NaN of a block kept; integers exact,
   half to even). The group records method, factors and source generation; a refresh recomputes only cells that changed source chunks reach.
7. **Writers of our own**: gzip from the standard library; a zstd encoder (hash chains, repeat offset, Huffman literals, fitted FSE tables)
   that is 4% smaller than libzstd level 3 on 240 GOES chunks and 7 times slower (raw/zstd.txt); libzstd decodes all of them. Checksums are verified on read.
8. Import of a host directory, or of S3 objects by reference; CLI `zeros3 array`, service `/_zeros3/v1/array/`, discovery `arrays: 1`.

## Held out (code/HOLDOUT.md, committed before the fetch; raw/held.jsonl; 2 interleaved rounds A/B/A/B; bytes agree within 0.01%, times as shown)
Objects way: zarr-python 3.5 writes over S3 to the pin, a snapshot per version. Array way: the candidate. Both zstd level 0, shards with inner chunks.
| step | ERA5 t2m, 24 h x 721 x 1440 f32: MB stored, array/objects | GOES-18 C08, 1500 x 2500 i16 |
|---|---|---|
| 1 first version | 27.8 / 28.4 (0.98) | 2.59 / 2.66 (0.98) |
| 2 sparse correction (40x40 at 3 hours; 100x100) | 0.56 / 1.38 (**0.40**) | 0.08 / 0.22 (**0.36**) |
| 3 growth, 12 hours appended (shape grows); next scan, dense | 27.9 / 28.4 (0.98) | 2.59 / 2.66 (0.98) |
| 4a other shards, same inner chunk | 0.10 / 34.3 (**0.003**), 0.2 / 0.9 s | 0.006 / 0.43 (**0.013**) |
| 4b map chunks to time-series chunks (24,64,64) | 51.9 / 56.2 (0.92), **3.2 / 0.7 s** | - |
| 5 three mean levels | 24.4 / 24.4 (1.00), 2.2 / 1.4 s | 1.09 / 1.11 (0.98), 0.36 / 0.23 s |
| 6 sparse edit, levels again | 0.58 / 0.79 (0.73), **0.09 / 1.4 s** | 0.60 / 1.17 (0.51), 0.19 / 0.21 s |
| store on disk at the end | 133 / 174 | 7.0 / 8.3 |
Every version of level 0 in both sets, read by zarr-python and TensorStore from its generation's S3 name, equals the numpy model, and `check -digest` equals numpy's (0 bad).
First useful slice by a new zarr-python client, medians of 6: ERA5 map at one hour 0.098 / 0.085 s, 24 hours of one point 0.136 / 0.150 (map chunks) and 0.066 / 0.067
(after 4b); GOES 256x256 0.082 / 0.071.
The objects way's own A/A spread is 0.06 to 0.15 s for the same read.

**Expectations.** Met: 1 (0.36, 0.40; bound 0.5), 2 (0.003 and 0.013, bound 0.05; 0.92 for the new unit, bound 1.1), 3 (0.98, bound 1.05), 5, 6 by medians
(0.90 to 1.15, bound 1.2; single first reads went up to 1.48 against a noisy objects time), 7 (0.98, bound 1.1). **Missed:** 4 for ERA5, 0.73 of the
objects way's bytes (bound 0.6; GOES 0.51): the store already deduplicates the level chunks that the objects way rewrites unchanged, so both store only what changed.
Its time was met (0.07 and 0.9 of the objects way).
**After the fact:** a first run of 4b took 37 s, decoding each source unit once per destination unit that it meets; units are now kept while a re-layout reads them
(3.2 s). The first slice of the array way was 0.25-0.36 s until the client's codecs and S3 client were warmed in both ways, as the objects way had them
from writing; the store was not the cause (the first GET of a new client took 0.07-0.1 s).

Development, GOES-16 C01 3000 x 5000 (raw/dev.jsonl, the pin against an earlier candidate): first version 15.8 / 16.4 MB, a 100x100 correction 0.32 / 0.95,
shards 1024 to 2048 0.026 / 1.46 MB in 0.08 / 0.39 s, levels again after a correction 1.06 / 2.25 MB.

## Proof
- Go (raw/tests.txt): a model of random writes, fills, re-layouts and resizes against byte arrays in 5 seeds (60 in the lab), with reopen; the
  9 arrays that zarr-python made (testdata/df217) by digest and strided selection; levels against the test's own downsampling, a refresh that computes at most 4 cells,
  full after retention dropped the source generation; shard economy; opaque arrays untouched, refusals that create no generation, a crc32c
  error named; crash copies at every hook before and after a write and a layout; 8 writers and readers; the service with an owner, S3 names
  and ranges on a shard index; bundle whole and from a base, and a host directory exported and imported again; fuzz of metadata and chunk bytes.
- Lab (raw/readers.txt): 5 seeds of 25 random writes read by zarr-python and TensorStore after export; levels of both methods for f32, i16, u64
  recomputed by numpy from the level above. raw/archive.txt: after `tree bundle-export`, import into another store and `tree export`, 9 of 9 arrays equal by both readers.

## Costs and limits
- Writing is slower than the objects way (ERA5 first version 1.0 s and 2.9 CPU-s against 0.4 s and 0.75): the zstd writer is 7 times slower than libzstd,
  and the server encodes what a client would. Re-layout into small time-series chunks costs 3.2 s and 7.6 CPU-s against 0.7 and 1.6.
- Server peak RSS 0.6 GB while re-laying out 100 MB of ERA5 (0.25-0.29 GB otherwise; objects way 0.13 GB on the server, whose client held the arrays).
  A selection is at most 2 GiB, a request body 512 MiB; larger arrays are written in boxes.
- No virtual references: arrays inside HDF5/NetCDF files are reached only through DF172's kerchunk views and cannot become array generations
  without copying their elements. No Zarr v2 stores, no consolidated metadata, no codecs beyond the list (blosc, lz4 and others are kept and refused).
- One host, loopback, one virtual disk; no power loss.

## For DF219
- **Taken:** section 16zz3 (before 17); command `array`; route prefix `/_zeros3/v1/array/` with ownerOps entries (GET show, read, diff, check;
  POST change, write, import); discovery field `arrays` 1; tree hook name `array-planned`; testdata/df217 (109 files from zarr-python 3.5).
- **Shared code that changed:** `pqUnzstd` is now `pqUnzstdCheck(b, want, out, verify=false)`, same behaviour; arrays call it with verify.
  No store feature, format, journal record, root kind or new import.
- Docs: OPERATIONS "Arrays", ARCHITECTURE "Arrays", ZEROS3_PROTOCOL "Array endpoints" and the discovery example, STATUS; srcmap.py has the row.
- Not regenerated: source map, producer sums (TestDF45ProducerIdentity fails until then), test costs (timings in raw/tests.txt).
- Not run, by assignment: scripts/validate.sh fast and authority, or any blanket suite.
