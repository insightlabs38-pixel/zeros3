# MA74: bit-exact GGML quantizer paths

DF39 `a87a40f2`, contiguous lines 105114–106990. [Selected patch](patches/final.patch)
and [reproduction](REPRO.md). These are CPU/allocator savings. They do not
change the model files, quantization quality, or persistent storage bytes.

## Selected changes

- **Cold IQ3_S grid:** replace 3,584 sorts of 512 entries with bounded
  integer-distance buckets. Grid points are odd lattice coordinates, so
  dividing their squared distances by four is exact; the first three populated
  distances and original grid-index tie order are retained. Cold median was
  167.8 to 9.7 ms in the basic ablation, and allocation 15.12 MB to 241 KB.
  The pre-sized variant reached 65,538 allocated B (one allocation vs about
  10,774) and 11.3 ms in a separate control. Complete neighbor table and
  all 28,317 values remained identical.
- **Hot IQ4:** index 481 byte-sized bins generated from the original codebook.
  Exact half-integer boundaries require flooring the scaled value, not rounding
  or shifting by a float bias. Preserve right-side ties and native NaN behavior.
  Isolated lookup (65,536 Gaussian-shaped values) was 2.48 to 0.52 ms. With
  16 x 1,024 weighted values, strict IQ4_NL was 5.65 to 1.84 ms, and strict
  IQ4_XS 5.55 to 1.73 ms in the isolated LUT ablation. FMA cases still pay
  rounded arithmetic and improved less. No change to stored bytes; row allocation remained effectively zero.
- **Importance matrix:** refuse counts the real payload could not hold;
  delay a large map reservation until observed tensor names justify it. Keep
  all existing first-to-last replacement and trailer behavior. Treat finite
  raw inputs and call-count-one exactly, while still dividing by the original
  float32 count for real normalization (no reciprocal). In a 65,536-entry
  duplicate-name stress control, allocation was 8,918,200 to 2,626,912 B.
  At 8,192 distinct names it was 1,114,811 vs 1,120,277 B; ordinary large
  vectors stayed near 3.18 MB. Timing varied on the shared runner; the merged
  distinct-input timing was 0.71 to 0.80 ms, so do not call parsing universally faster.

## Rejected or narrowly useful

- Clamping every large map to 4,096 entries reduced duplicate cost but raised
  distinct-name allocation from 1.11 MB to 1.51 MB; not selected.
- Binary16 leading-zero normalization matches every bit pattern but did not
  improve the measured normal-heavy and mixed populations; not selected.
- Cached K-row products were exact but mixed/slower on representative
  weighted Q3_K and Q4_0; no default change. Retain as a tuning alternative,
  not a general quantizer speedup. The exact IQ4 comparison tree is useful
  fallback evidence, but the compact lookup won the isolated hot case. Hoisting
  repeated IQ3 weighted products was exact, but slightly slower on the strict
  lane and inconclusive on FMA, so it remains separate.
- Same-output speedups cannot justify changing FMA contraction order, the
  producer's IQ3 abort behavior or the scratch codes visible across blocks.
  The wire test retains the original oracle for those choices.

The merged patch independently reproduced 148.95 to 9.65 ms cold and
15,121,408 to 65,536 B/op, and strict IQ4_XS 6.46 to 1.55 ms on the synthetic
weighted panel. The warm benchmarks and cold initialization are separate.

## Exactness and portability

All 271 preexisting independent llama.cpp output hashes, the table and
1,000,000 random/edge IQ4 index checks, all 65,536 half bit patterns, each
finite midpoint and the 2,000,000-sample FMA arithmetic reference passed.
A fresh 16-caller IQ3 race run and six additional scoped race tests passed.
With hardware FMA disabled for Go, all 271 golden hashes still passed.
The standard-library single-file build and go vet passed. Read
[median and range receipts](raw/medians.tsv) and the [native exact](raw/exact-final.txt)
and [race](raw/race-final.txt) logs rather than using the kernel time as an
end-to-end model estimate.

Eight [ordinary model suites](raw/native-model-only.txt) passed, including
four native Q4/IQ3/IQ4 derivation profiles, retained imatrix/source bytes,
wire fidelity and raw fallback. All five
[historical feature fences](raw/native-historical-fixed.txt) passed after
providing the archived sources and disabling VCS stamping for their standalone
builds. There was no change to feature rules.
