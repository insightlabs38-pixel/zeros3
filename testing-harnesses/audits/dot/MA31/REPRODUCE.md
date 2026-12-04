# Reproduce MA31

Use Linux amd64, Go 1.27.0, Git and Zstd CLI. Prepare a clean root Go test directory from `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356` using the checkout's tracked Go files and go.mod. Copy its untouched zeros3.go plus this audit's code/ directory to separate scratch as described below. Check the baseline `sha256sum zeros3.go` is `24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1`.

    mkdir -p raw
    bash code/prepare.sh /path/to/zeros3-git d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356
    bash code/run.sh /path/to/DF37-root-tests compile stock ahead scan dec fixed elf tarhash zsunit walk preorder scratch scandirect
    bash code/run.sh /path/to/DF37-root-tests exact stock ahead scan dec fixed elf tarhash zsunit walk preorder scratch scandirect
    bash code/profile.sh
    bash code/run.sh /path/to/DF37-root-tests screen ahead scan dec fixed elf tarhash zsunit walk preorder scratch scandirect
    python3 code/summarize.py dec > raw/metrics-dec.tsv

Scripts run from scratch. The fixture preparation uses the immutable tree and standard external Git/Zstd binaries (binary paths/outputs vary by tool version; see fixture SHA-256). Both TARs and Merkle archives are constructed inside the test binary. The independent ELF fixture is generated from bounded, valid sections with an overlapping partition plus two system executables as held-out shape controls. Exact receipts require identical bytes, recipe digest, dependency order and component count; do not compare wall time across unlike inputs or treat order equality as the whole proof. ELF coarse ReaderAt refusal reuses the baseline per-entry path; it is not an exploit exercise.
Restore the tracked fixture directories testing-harnesses/testdata/i1b-codecs testing-harnesses/testdata/b2-seek, and testing-harnesses/z3/zstdz3/testdata from that exact Git SHA into the native test tree (not the patch workspace). The first qualification preflight was missing those directories; it is preserved separately as a setup failure, not a code verdict.

Individual source variants are alternatives or independent deltas, as indicated in the README. They are each generated from the same SHA; code/run.sh checks each diff against a separate copied baseline with git apply and compares the resulting source. No root Git edits. Scripts record -benchmem with five alternating pairs, GOMAXPROCS=4, excluding test fixture setup. The allocation profile is a sampled decomposition over a stock process, not accounted heap occupancy.

For lineage reconciliation, build `go build -o variants/decl-delta code/decl_delta.go`. Run with old and new zeros3.go files to get per-symbol deltas or with one source for the inventory. Pass the unmodified audit coverage ledger to `python3 code/coverage.py /path/to/zeros3-git prior-COVERAGE.tsv zeros3.go variants/decl-delta` for the impact of changed declarations only. Missing historical declarations are migration leads, not unreviewed line padding.

Use the exact MA31_SELECTION feature list recorded in the closing report when compiling the combined `selected`. Compare the generated diff with the archived selected patch. The closing runner additionally measures actual store manifest ReaderAt and file-backed full ELF construction, then runs affected production integration, race, valid-input ELF fuzzing and a standalone build.

In benchmark labels only, “SHA1”, “SHA3” and “SHA4” denote Merkle tag numbers, not algorithm names. The fixtures use SHA3-256 for tag 1, SHA-256 for tag 3, and 16-byte SHA-256 for tag 4. The path-scope ablation is `bash code/native-ablate.sh /path/to/DF37-root-tests`; it compares real manifest-backed reads for source-specific read-ahead and the independent speculative direct preorder arm.

The chosen list is `MA31_SELECTION=dec,scratch,elf`. In fresh scratch compile/exact-check it, then run `bash code/qualify.sh /path/to/DF37-root-tests selected`. To reproduce/restage the longer confirmations after the physical binaries and overlays exist, run `bash code/finish-qualification.sh /path/to/DF37-root-tests selected`. This captures seven fixed-five-operation pairs for the real store-backed lanes, preserving the initial short benchmark tape as a separate result.
