# DF135-I3: predict residual literal streams from native COPY diagonals

**Held format/pricing research, not an accepted source change.** Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`, engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`. This tests the actual residual literal population *after* native approximate COPY matching, not the much larger raw pre-delta body.

## Approach

Build a native matcher on the exact base, form the native XD envelope with the current COPY/residual/demotion logic and use the actual native publication choice (static/LZRC/DEFLATE). For each resulting native frame, lower the actual payload to executable operations. Leave every COPY and residual COPY byte and coordinate unchanged. For an ADD, derive a tentative base address from the current COPY's diagonal, or the next COPY's diagonal, if the full span is available in the same referenced base. Encode a reversible bytewise XOR or modular subtraction. Compare unconditional left XOR, left subtraction, selective left (>=25% equal bytes, >=8 bytes), unconditional right subtraction, and a dual-neighbor selector. The dual mechanism tries both arithmetic transforms from both neighboring anchors for literals >=32 bytes; a cheap local exact DEFLATE price decides the literal trial, then full native static program bytes decide the frame. All metadata (explicit research tag, selection bitmap or literal selector bytes, changed length varint) is charged. Native static raw is a control. No frame is accepted when it is larger than native publication.

Every experimental payload is decoded through the real native `scLower`, then the explicit predictor is inverted, and the entire frame and whole-object SHA-256 must equal the original target bytes. The experimental selector is not an existing supported format; it does not bypass old readers or reinterpret existing formats. For the chosen per-frame options, count the exact distinct 64KiB base-page footprint, and the additional theoretical lazy footprint for 4KiB samples every 64KiB. This is not physical I/O timing, nor proof that a future eager frame decoder could retrieve just those 4KiB values.

## Evidence

Two real consecutive Go source pairs, the corresponding two compiled Go 1.27 ELF type-section pairs (exact binary hashes in raw), and concatenated identically named files from public Gateway CRD and CLDR dates versions. Source/ELF corpus is the actual revisions in the prior native studies. Structured corpus pairs use sorted shared names and a 4 MiB bound; raw logs contain exact concatenation digests. First split using only left predictors: only one ELF frame improved by 259 bytes. The second pass adds right-anchor and per-literal dual-selector trials; all six panels round-trip exactly.

| Family | Actual stock envelope | Best with new predictors | Saving | Chosen frames |
|---|---:|---:|---:|---:|
| Go source 1 | 27,477 | 27,477 | 0 | 0 |
| Go source 2 | 98,980 | 98,980 | 0 | 0 |
| ELF type section 1 | 231,480 | 228,845 | 2,635 (1.14%) | 3/32 |
| ELF type section 2 | 293,180 | 290,228 | 2,952 (1.01%) | 4/34 |
| Gateway CRD | 49,478 | 49,478 | 0 | 0 |
| CLDR dates | 22,754 | 22,754 | 0 | 0 |

The new predictor transforms 46,528 and 82,959 literal bytes in the selected ELF frames. Summed native base-page footprints stay at 206/333 respectively, and the sampled lazy small-range footprints stay at 104/150. Those observations make local residual structure worth further research, but the absolute improvements are small and concentrated in one datatype already subject to native type-section normalization. Fully transforming the literal stream often makes it much larger across all cohorts. The selective dual lane also requires extra encoder trials and an additional format interpretation. No evidence justifies native format expansion on this panel alone.

## Literature and implications

- [Percival, Naive Differences of Executable Code and original bsdiff](https://www.daemonology.net/bsdiff/): aligned bytewise subtraction is useful for executable relocation churn. ZeroS3 already exploits this in native residual copies; the question is what margin remains in its ADD population.
- [RFC 3284 VCDIFF](https://datatracker.ietf.org/doc/html/rfc3284): separate unmatched-data, instruction and address streams make conditional secondary coding possible; the proposed semantics are not standard VCDIFF and cannot be labeled as such.
- [ZipLLM, NSDI 2026](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf): XOR on aligned tensor elements exploits structural properties of model variants; evidence for trying bitwise residuals, not evidence that bytewise arbitrary ADD streams have the same distribution.
- [LoopDelta, ATC 2023, section 4.4 and Table 2](https://www.usenix.org/system/files/atc23-zhang-yucheng.pdf): base-fragmented references increase restore cost; selective admission trades density against I/O. A storage candidate must price its additional physical reads even if arithmetic decode is cheap.

A potential follow-up is an explicit compact selector shared across adjacent literals plus a comparison with native ELF type normalization, or a deliberately scoped tensor/column panel. Prefer a verified base-aware price model and actual range measurements before adding a new generation or a default.

Reproduce with Go 1.27.0 and the pinned engine plus code. Set `ZEROS3_PRED91_ROOT` to the same corpus parent (`wholetrace47/corpus/`, `exe71/<revision>/zeros3`, `ref72-structured/gateway-crd/{01,05}`, `ref64-structured/cldr-dates/{01,02}`). Follow the acquisition provenance in independent units 065, 070, 071, 077/087. Run:

```sh
go test -c -o /tmp/pred91.test zeros3.go zeros3_backlog_pred91_test.go
GOMAXPROCS=2 /tmp/pred91.test -test.v -test.run '^TestBacklogPred91$'
```

Both independent first and extended panels pass with full exact byte identity. No production format, engine or cumulative change.
