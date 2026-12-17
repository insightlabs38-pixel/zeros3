# DF35 method

**Harness.** F16's engine cost harness (`code/zeros3_f16_cost_test.go.txt`, tag `f16cost`; audit/df-f7-f14
4e8644d3) drives the real engine in process: one writer, sequential PutObject, then the maintenance chain
gc -> repack (compress, recompress, max-live 100) -> compact (authority defaults) -> gc, and charges every file
by class (st_blocks) and every pack record by kind (chunk / manifest / dictionary / framing). After each stage
it reopens the store cold (fresh Store, `ZEROS3_CHUNK_CACHE_MIB=0`), HEADs and GETs every key (SHA-256
checked), lists the bucket in pages of 1000 and, with `F16_VERIFY=1` (added here), runs `Verify(true)`.
DF35 added only `F16_PRESET` (explicit-context screening, `code/zeros3_df35_preset_test.go.txt`) and the
verify switch. Copy both `.go.txt` files to the repo root as `.go` to build.

**Phase A (cost map).** DF34 engine (07c18cfa), default v1 lane and the opt-in binary lane (J2 +
journalbin + manifestbin) on npmA, jsonA (F15/F16 dev pins) and 20,000 synthetic ~1 KiB objects:
`raw/dev-df34-engine.jsonl`. It reproduces F16's map within a few bytes per object.

**Screening (dev only).** Explicit contexts built by COVER from the store's manifests (`m`) or manifests +
small objects (`mc`) through the existing `repack -preset-dictionary` path (`raw/dev-explicit-preset.jsonl`);
then the native automatic context at 32 KiB (`raw/dev-context32k.jsonl`), 16 KiB and 8 KiB
(`raw/dev-context{16,8}k.jsonl`). One fix during screening: the first train/held-out split by position put
every chunk in one half and every manifest in the other (batches interleave them), so synth never admitted;
the split is now by digest bit. 16 KiB chosen: equal bytes to 32 KiB, 40% less maintenance CPU.

**Confirmation.** FROZEN.md (rules R1-R5) committed in ec0ecf2a before `code/fetch_df35.py` fetched the
holdout (F16's H-npm, H-json2, H-ver, never measured by DF35, plus the new D-npm; input lists with
SHA-256 in `raw/inputs-*.tsv.gz`). DF34 close and DF35 engines ran alternately, sequentially, nothing else on
the 4-vCPU host. Post-holdout (labeled): three repeats of the two large controls to size read noise.

**Limits.** Hot tier only (the context is not used in cold LZRC packs by design); one host; page cache not
dropped between stages; process-level measurements, no signed HTTP lane for the byte metrics (the engine paths
are the ones the handlers call); no remote provider; no power-loss testing.
