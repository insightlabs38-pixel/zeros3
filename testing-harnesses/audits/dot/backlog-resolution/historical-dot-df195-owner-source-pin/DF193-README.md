# DF193: code records, machine code stored by the fields of its instructions

Contributor slot 2 to DF195, which integrates and runs the gates. Pin research/next 63e85fbd (DF188-DF191, engine 6979dffe). MB = 10^6 bytes, KB = 10^3 bytes of packs.
Host: 4 vCPU, 15 GiB, Go 1.27.5. "Atlas" is in no branch; DF106-116, 132-139, 152-155, 173, 174, 190 and the source were used.
**Outcome: pack codec 17 (store feature `packcode`), on by default, chosen per record from the bytes. Settled stores of native files end 5-13% smaller, online, for 2-21% more maintenance CPU.
Cold first reads of such files take 1.2 to 1.9 times as long.**

## Where the residual was (settled stores of the pin, raw/dev.jsonl)
| packs, KB | all | static records (codec 10) | |
|---|---|---|---|
| oxlint addon, 4 platforms / esbuild, 2 platforms / NumPy, both CPUs | 22068 / 9303 / 32288 | 20583 / 6648 / 21497 | machine code |
| chart.js, gateway CRDs, Highcharts, CLDR names | 189, 109, 3290, 1792 | 169, 0, 84, 168 | 3 to 5 packs each, mostly references already |

Numbers, tables and text have coders of their own; machine code went through the general one. DF109's normalization is for Go files, by container, and opt-in.
**Compared first:** a reference shared by packs (nothing to share among 3-5 packs; DF132 never saw over 8), Huffman tables shared by a pack (1-4% of small records by DF135's estimate, not measured again).

## What was built (zeros3.go 4b7)
1. **x86-64**: a table-driven reader of instruction lengths takes each instruction apart: opcode bytes with ModRM and SIB, displacements, immediates and jump distances of 8 and 32 bits, each a column. Targets of calls and
   RIP-relative addresses become absolute, so that a function called twice is the same bytes twice.
2. **AArch64**: words stay whole, since splitting them lost what repeats; BL and ADRP become absolute, and literals are coded by their place in the word.
3. **Static blocks with contexts**: up to 8 literal codes, chosen by the byte before (x86-64) or lane and byte before (AArch64); no adaptation.
4. **A detector** from bytes alone: pairs of a REX prefix and a common opcode, or the top byte of words in one lane. It finds code at any offset, between data too (runs of 1 KiB). ELF, PE and Mach-O are never parsed.
   Where it is certain, the numeric, table and static trials are skipped, and the planner prices the chunk at 3/4 of DEFLATE.
5. **Huffman tables by doubling**, 3.1 times faster to build, for all static records and programs too; same tables, same bytes.

A misread instruction costs bytes, never exactness: every byte is in one column, and a decoder refuses columns that are not used up. The proof stays the record's SHA-256.

## Held-out results (code/HOLDOUT.md, committed before the fetch; two interleaved runs an arm, sizes of a family equal within 0.8%; raw/hold.jsonl)
| store, all releases kept | end, KB allocated | | maintenance CPU | whole reads, CPU | records of code, new / best of the pin |
|---|---|---|---|---|---|
| rollup addon, 4 platforms (Rust) | 3547 to 3092 | **-12.8%** | 1.21 | 1.8 | 0.82, 0.82; ARM 0.86, 0.88 |
| grpcio (C++) | 9523 to 8425 | **-11.5%** | 1.08 | 1.5 | 0.79 |
| lxml (C) | 5681 to 5198 | **-8.5%** | 1.10 | 1.2 | 0.79 |
| pydantic-core, AArch64 (Rust) | 2683 to 2523 | **-6.0%** | 1.02 | 1.0 | 0.88 |
| lefthook, both CPUs (Go) | 11719 to 11092 | **-5.3%** | 1.05 | 1.4 | 0.78; ARM 0.86 |
| i386, ARM and RISC-V code; WebAssembly; three.js; fonts | level (at most 0.1%) | 0 | 0.94-1.03 | level | none, but 2 of i386 |

- **Missed:** lxml (10% expected), lefthook (8%), pydantic-core by a hair (6%: 5.96), and rollup's CPU (1.20 allowed; 1.11 when run again). A third of lxml, grpcio and lefthook is delta programs, which gain nothing.
- Bytes written 0.93-0.99. Development: oxlint -12.6%, NumPy -7.7 and -8.5%, esbuild -8.1%, chart.js 0; CPU 1.05-1.15 (before the last change of the detector).
- A screen, not a measurement of the engine: over the x86-64 oxlint addon the first prototype took 5.64 MB in chunks, `xz -9e` with its x86 filter about 5.9 in units of 90 KB (a third of them, scaled), 4.81 as one file.

**Cold reads** (one core, caches purged, 2 rounds of 3000; the pin against itself 0.9-1.1; raw/reads.txt), p50 in us, pin to new:

| | 4 KiB | 64 KiB | 1 MiB | p99 |
|---|---|---|---|---|
| rollup | 386 to 704 | 548 to 988 | 3171 to 6023 | 2.1-2.2x |
| grpcio | 552 to 840 | 977 to 1486 | 5676 to 10004 | 1.8-2.0x |
| pydantic-core | 565 to 692 | 960 to 1184 | 6547 to 8252 | 1.2-1.4x |

This is the price. Records decode at about 150 (x86-64) and 240 MB/s (AArch64), static ones at about 500. By the planner's rates (4 KB for a ms of whole reads, 20 bytes for a us of small ones) rollup saves 57 KB an object for about 7.
**For DF195:** `packCode` is the one switch, if the group prefers the reads.

## Tried and not kept
- Fields of AArch64 as columns: 1% instead of 9%. x86-64 left in place with contexts: -16% instead of -19 to -23%. Contexts instead of matches per column: worse everywhere.
- Code records for the literals of delta programs: 0.1% (esbuild) and 0.8% (NumPy) of them; they are too short to hold instructions.
- 16 tables (0.15% smaller, more to build), 4 (0.9% larger); a second clustering (nothing).

## Limits
- One host. Only x86-64 and AArch64. Reference pages with code stay static (DF194 owns them), and a price for slower reads is not in the planner.
- Old packs are coded again only by `repack -recompress`, at its bar: 25% by default, which most miss (rollup 13%). Older builds refuse a store with code records and leave it unchanged (raw/compat.txt).
- The table builder came after the held-out runs. Four families ran once more on that engine: the same sizes (raw/hold-final-engine.jsonl).

## Tests (raw/tests.txt, raw/defects.txt). No fast, authority or other blanket gate was run
- 9 new tests, 7 s, and 2 fuzz targets. With 100 named neighbours in normal mode: one failure, TestDF152ArchivePlan, **which the pin has for the same seeds**; not fixed here. Retire-all, 23 tests: 0 failures.
  Race clean on four tests; 640,000 fuzz runs clean. Of 15 planted defects 13 are caught, three of them only after a test was added; one changes nothing, one leaves the refusal to the SHA-256.
- Only DF135's fixture for DEFLATE records changed: it switches code records off as it does the others. No assertion changed.

## For DF195
- **Taken: pack codec 17, feature `packcode`, section 4b7.** Codec 16 and `packref3` are DF194's: the codec lists (`checkPackLengths`, `packSelfCoded`, `publishCheckedPack`, two feature lists) will conflict textually, nothing else should.
- `packCompressor.code` goes wherever `tab` goes. `scEncoder.block` is split into `start`, `parse`, `reprice`; `scDecoder.lz` into it and `sequences`. A coder of pages could call `mcRecord` and `mcDecode`.
- Regenerate source map (one new row in srcmap.py) and producer sums; add the costs of 9 new tests (raw/tests.txt).
- Commit d62d9e65 added a 5 MB Python wheel by mistake, b7dc5bbf removed it. It stays in this branch's history, as that is not rewritten; a squash merge would keep it out of research/next.

Commands: `export S=<scratch>`; DF155's fetch155.py with code/collections.tsv; DF168's bld.sh; code/ab.sh, cmp.py, census.py; labs: *_test.go.txt in the root. Read: xz's x86 and ARM64 filters and the literature on split instruction
streams from memory, no document was fetched; perf-book was not consulted.

