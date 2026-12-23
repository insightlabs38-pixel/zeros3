# DF109 non-Go native ELF units: physical layout experiment

Independent DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e / engine 09f279f0e8ef237400e423185b922abaf96ff9e2. DF109 reported that non-Go ELF images were not suitable for the Go-specific normalization path and proposed units from symbol tables or FDE ranges. This first study establishes actual multi-version non-Go evidence. It tests storage-only byte layout transformation, not execution, instruction modification, or vulnerability analysis.

## Authentic independent corpus

Use publisher [ripgrep release assets](https://github.com/BurntSushi/ripgrep/releases/), x86_64-linux-musl binaries 14.1.1, 15.0.0, 15.1.0 (Rust, stripped), plus independent C zstd binaries compiled from [official zstd release sources](https://github.com/facebook/zstd/releases), 1.5.5, 1.5.6, 1.5.7, with the same GCC -O2 -g0 command and local toolchain. All archives, resulting binaries, readelf FDE inventories, build logs and SHA-256 receipts are retained or reproducibly referenced. Ripgrep binaries are never executed. Recreate C source artifacts via tar extraction and make -j2 zstd CC=gcc CFLAGS="-O2 -g0".

Use native Go debug/elf to identify actual file-backed section spans or function symbol ranges within .text; for stripped Rust use actual readelf FDE PC intervals mapped to file bounds and stable exact-content unit hash sorting. The prototype chooses disjoint intervals, represents every remaining actual file byte as an exact gap, concatenates selected spans by name (symbolized C) or bytes-derived key (FDE stripped Rust), and carries a compact position/length sidecar. Every source and target exact partition is independently restored. No normalized instruction operands are assumed. The FDE acquisition uses an external readelf tool for research; this is not a claim of a new zero-dependency ELF-native parser.

Native raw and reordered actual byte streams use the same real XD matcher/framing/static publication and native physical packed record/ordered recipe comparison from unit111. Both source and target files, including all padding and metadata, decode back byte-for-byte.

| Pair | Raw physical pack+recipe | Section-order arm | Function/FDE-unit arm |
|---|---:|---:|---:|
| ripgrep 14.1.1→15.0.0 | 4,001,730 | 4,005,111 (+0.08%) | 4,762,177 (+19.00%) |
| ripgrep 15.0.0→15.1.0 | 2,296,528 | 2,306,734 (+0.44%) | 2,690,453 (+17.15%) |
| zstd 1.5.5→1.5.6 | 542,769 | 547,243 (+0.82%) | 561,313 (+3.42%) |
| zstd 1.5.6→1.5.7 | 530,942 | 532,096 (+0.22%) | 551,199 (+3.82%) |

Rust FDE units cover ~3.63–4.07MB in 4,941–8,343 intervals, with 46–78KB raw map sidecars. Symbolized C units cover ~0.77–0.80MB in 1,093–1,114 intervals with ~9KB sidecars. All eight transformed source/target comparison arms and four raw arms reconstruct exact original bytes through actual native XD and physical pack verification.

## Disposition

Held negative evidence for mere physical reordering. Neither cheap section ordering nor actual stable function/FDE-unit ordering outperforms the existing raw native delta in this panel; the FDE exact-content key cannot retain relative positions for changed units, and the native global matcher already obtains much of the easy relocation-insensitive reuse. A semantic section-relative operand representation or robust function alignment might still improve the changed bytes, but needs its own bounded storage-only exact scheme and native read-cost evaluation. Do not integrate a new normalization format based just on function boundaries. Corpus and complete test/negative receipts are reusable, with a reproducible C build control.

Reproduce with Go 1.27, exact corpora and FDE receipts from readelf -wf, both code files and TestBacklogELF116 with ZEROS3_ELF116_ROOT pointing at the input directory. No native or cumulative work.
