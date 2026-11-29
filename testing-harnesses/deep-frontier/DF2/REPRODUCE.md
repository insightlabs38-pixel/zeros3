# Reproduce DF2

Use Linux, Go 1.27.0 and zstd 1.5.7. The recorded run used two cgroup CPUs, an 8 GiB memory limit and a 4 KiB overlay filesystem. Use a clean detached checkout of the freeze commit named in the report for confirmation. Leave the ordinary replay scheduler at its default and keep other CPU-intensive jobs out of the signed trials.

1. Populate `ZEROS3_DF0_INPUT` from [DF0's input manifest](../DF0/REPRODUCE.md). Populate `ZEROS3_DF2_TYPESCRIPT` with the pinned `1/package.tgz` and `2/package.tgz` inputs listed in [GF2's held-out manifest](../../grand-frontier/GF2/heldout.json). The latter is a DF2 development regression fixture.
2. Download the eight research confirmation archives from the release servers in [preregistration](PREREGISTRATION.md). Assign their directory to `ZEROS3_DF2_CONFIRM` and verify every compressed SHA before any run. Repeat from a second independently downloaded copy of the files.
3. Build the legacy GF7 reader from `618ccd09586ec3bb04dae042a73bb09603576b21` and set `ZEROS3_DF2_LEGACY` to its binary. All other executable comparisons use the current test build.

```sh
export GOMAXPROCS=2
go test -v -timeout 40m -run '^TestDF2NativeHistory$/^(curl|lua|nginx|typescript)$' .
go test -v -timeout 25m -run '^TestDF2(ProgramPanel|ExternalControls|ComposedBasis)$' .
ZEROS3_DF2_SERVICE=1 go test -v -timeout 35m -run '^TestDF2NativeHistory$/^(zlib|make)$' .
ZEROS3_DF2_REVERSE=1 go test -v -timeout 25m \
  -run '^TestDF2NativeHistory$/^(zlib|make)$/^prefix-(2|4)$/^(archive|relative-oldest)$' .
go test -race -timeout 15m \
  -run '^(TestDF2(CompactAuthorityEdges|CompactBasis|Corrections|RelativeDistanceCodes|RelativeFrames|RelativeAuthorityNegotiation)|TestGF7(TranslatedAuthority|TranslatedControl|PublicationCuts)|TestGF8(CompiledSnapshotRepair|BitPatchBoundaries)|TestDF0GenericRepairDiscovery)$' .
go test -run '^$' -fuzz '^FuzzDF2RelativeFrame$' -fuzztime 5s -parallel 2 .
go test -run '^$' -fuzz '^FuzzGF7TranslatedFrame$' -fuzztime 5s -parallel 2 .
go test -run '^$' -fuzz '^FuzzGF8TranslateIndex$' -fuzztime 5s -parallel 2 .
```

The prototype panels are small standalone packs and compiled replay probes. Compare their file and payload figures within the panel. Use `DF2STORAGE` for full native allocation. The latter includes closed-store pack and metadata blocks using `st_blocks × 512`. The most recent attribution records contain the count, logical bytes, packed payload and loose allocation in that order. Historical receipts have three columns and omit loose allocation. Locate the digest once in each state and assign visible CDC before additional basis, before program and recipe. `other` includes the B9/B10 authority closure and objects kept only by an old snapshot. Snapshot stages repeat finalization and can alter pack rounding.

The one-client reads use an ordinary signed loopback server and exact per-request body comparison. `DF2READ` process CPU, allocation, GC and I/O span the whole mix. Each round has eight samples per class. Use the samples and cross-round medians for comparison. The maxima from these small mixes give no reliable p99 estimate. The service controls report page eviction, cold reads, and mixed activity independently. Namespace probes use separate store clones.

The original frozen run includes the zlib compiler refusal. For the compatibility case, run the corresponding command from the revision described in [COMPATIBILITY.md](COMPATIBILITY.md). `ZEROS3_DF2_CMARK` points at the independently pinned cmark tag archives.

```sh
go test -v -run '^TestDF2LargeLegalFrame$' .
ZEROS3_DF2_SERVICE=1 go test -v -timeout 25m -run '^TestDF2NativeHistory$/^(zlib|cmark)$' .
ZEROS3_DF2_REVERSE=1 go test -v -timeout 25m \
  -run '^TestDF2NativeHistory$/^(make|cmark)$/^prefix-(2|4)$/^(archive|relative-oldest)$' .
```
