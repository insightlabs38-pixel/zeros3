# DF214: datasets with versions, exact change feeds, and Iceberg tables of plain directories

Contributor slot 3 to DF215, which integrates and runs the gates. Pin research/next b1a0a294 (DF208-DF211, engine 13e90f42). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. Used: DF172, 173, 175, 179, 182, 188, 204, 205, 207, 210, 211 and the current source; Iceberg's specification and what its three implementations do (pyiceberg 0.11.1, DuckDB 2.0.1, Spark 4.0.1 with Iceberg 1.10.1).
Puffin and Arrow IPC were not used: a feed needs no index, and JSON lines are read by all. perf-book was not consulted. DF215 took tables that other engines write (closure, clone, export, import), so this is the other direction.

## What was missing (cost map on the pin)
- A capture keeps a version of a prefix exactly, and `capture diff` lists 100 names. **Nobody could take the difference and work with it**: no digests, partitions, records or schemas, no end that proves it complete, no way to get the files that are new, or a part of them.
- **No engine could query an old version.** `add_files` of the table formats names the dataset's own keys. Once a job overwrites one file in place, every snapshot with it is broken (below: 0 of 11 versions readable).
- Compared, not taken: metadata over the live keys (that defect), a view per version (one engine, for a time), a second record of what a version is (captures say it already).

## What was built (zeros3.go 16ze3; OPERATIONS and PROTOCOL "Versions of a dataset")
1. **`dataset changes -since M S@N`**: lines of JSON with path, partition, SHA-256, records, schema; `added`, `removed`, `replaced`, `renamed`. By content, so what was stored again is unchanged. The same request gives the same bytes. A pruned base is refused (410), never guessed at.
2. **`dataset fetch`**: the files of a version or of the changes, each proved by its SHA-256, resumed after an interruption, in place at once. `-where region=eu` selects before the comparison.
3. **`dataset publish S s3://tables/t`**: each capture that the table lacks becomes a snapshot of an Iceberg table (format 2), with a tag `capture-N`. Files are taken by reference under names of their own, `data/PARTITION/SHA-256.parquet`, so the snapshots
   outlive overwrites, pruning and the dataset. One transaction, conditional on the pointer that was read. Schemas evolve, bounds and partitions prune, `-keep` expires. The same publications make the same table, byte for byte, also on another server.
4. No store feature, format, root kind or journal record is new. Online and on stopped stores.

## Held out (code/HOLDOUT.md, committed before the fetch; raw/held.jsonl, medians of 3; raw/confirm.jsonl, one round of the final engine)
Real files with their real layouts; appends, rewrites in place, a new column, deletions, one empty change. Every version is compared over all rows and columns.

| | Bitcoin transactions, 45 days, 13 versions | GHCN climate, 24 years, 11 versions | NYC green taxi 2024, 11 versions |
|---|---|---|---|
| **versions read exactly: DuckDB / Spark** | **13 / 13 of 13** | **11 / 11 of 11** | **11 / 11 of 11** |
| pyiceberg reads | 13, but null lists as empty | refuses untyped columns | 11 |
| all versions into the table, s: **publish** (with captures) / pyiceberg `rewrite` / `add_files` | **0.34** / 3.6 / refuses INT96 | **0.38** / refuses / refuses | **0.30** / 3.2 / 0.66, 0 of 11 readable |
| server wrote, MB: publish / rewrite | **0.79** / 60.9 | 0.94 / - | **0.52** / 28.0 |
| version to version, MB: feed / whole | **40** / 530 | **7.0** / 62 | **11.6** / 137 |
| the same, s: feed / whole / list and compare | 0.34 / 1.30 / **0.20** | **0.38** / 1.76 / 0.98 | 0.22 / 0.66 / **0.10** |

- **20 000 small files** (synthetic, raw/scale.jsonl): a version with 20 changed files is captured in 60-70 ms, published in 130-300 ms (29 kB written for new files, 1.1 MB if files scattered over all partitions went, as their manifests are written again); its feed takes 90-150 ms. First publication 0.63 s.
- A count kept by the feed alone, outside of the engine, was right in every version and read 11 to 14% of what counting anew reads.

**Expectations.** 2 to 6 are met. **1 was missed as measured:** two Bitcoin versions of 13 "differed" for DuckDB and Spark. The cause was the comparison: DuckDB takes the order of a nested struct's fields from the first file. With fields compared by name (after the fact) all
versions are right, and the older numbers in held.jsonl stay as they were. Listing and comparing is faster than the feed for few files: it starts no process and opens no view, and it only knows the live state.

## What real files taught
- **Spark takes milliseconds for microseconds, silently**, in its reader by columns, and fails on encodings that pyarrow writes by default for booleans. The table switches that reader off for such files.
- **DuckDB returns nulls in the other columns** if one column of a file has no ID. NOAA's and New York's files have columns without a type; these now have an ID in the names, and a type once a file gives one.
- Taxi 2023 (development) has a column that is `double` in January and `long` in February. No Iceberg table can hold both files; it is refused with file and column, and `-only` passes over such versions.

## Proof
- 12 random histories read by a reader in the test that shares nothing with the engine: every tag is its capture, every snapshot its parent and its entries, no object in the location that no snapshot has; with pruned bases, expiry, merged manifests, and the dataset deleted and collected.
- Feeds between all pairs of 12 versions, both ways, applied to the one give the other; feeds cut anywhere are refused. Copies of the store at each step of a publication: before or after. Six publishers at once.
- 58 of 58 planted defects caught, seven only after tests were made stronger. Both storage modes, race detector, 3.8 million fuzzed inputs (raw/tests.txt); 33 kinds of files against three engines (raw/readers.txt); commands with SIGKILL (raw/cli.txt).

## Limits
- `publish` is the table's only writer. If another program commits, it stops. A reader in the middle of a query of an expired snapshot fails, as with any expiry.
- Refused: unsigned 32 and 64 bits, nanoseconds, times in ms, half floats, a column with types that do not fit. A column that all files lost stays, null. No bounds for floating point (a file may have NaN and not say so) and nested lists.
- Spark cannot read 8- and 16-bit unsigned columns, nor files where a nested column has no type yet; both fail loudly. Files are the unit: a rewritten file is read again as a whole.
- Not below an owner's address. One host, loopback, SIGKILL and copies at hooks, no power loss.

## For DF215
- **Taken:** section 16ze3 (DF213 has 16ze2), route `/_zeros3/v1/dataset`, discovery `dataset` 1, commands `dataset changes|fetch|publish`, testdata/df214, error code `VersionExpired`.
- **Descriptors.** Out: `DatasetPublished` with `metadata`, `etag`, `table_uuid`, `snapshot_id`, `capture`. A catalog (DF212) can take `metadata` as it is, **to read**: a commit through a catalog makes the table foreign to `publish`. `iceberg` commands (yours) can verify, clone and export
  it; it lies in one location, format 2, no delete files. In: any capture with a snapshot member, also one that was sent (`capture send`). A view of DF213 selects row groups of the same captures.
- **Changed elsewhere:** `pqProject` reads the footer through `pqFooter`; `runDataset` dispatches; `peerReplaySafe` knows the route. No fixture or assertion of others was changed.
- Avro and manifests are written here for this table alone (`avroFile`, `iceManifestSchema`); if DF212's or yours can write the same bytes, one can go.
- The source map is regenerated (srcmap.py has the row). **Not regenerated:** producer source and sums (TestDF45ProducerIdentity fails until then), test costs (seconds in raw/tests.txt). **No gate was run**, by assignment.
