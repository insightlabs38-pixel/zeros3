# DF174: recipes that name the compressor

Baseline research/next 11517b73 (DF168-DF171, engine 2a7608a9). Contributor slot 3; DF175 integrates, qualifies and publishes. MB = 10^6 bytes, CPU = seconds of the process.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; its speed varied up to 2x, so times are only compared within a run. "Atlas" is in no branch. audit/f56 held a claim and fetch code, no results.
**Outcome: a gzip or ZIP container whose compressor is known is described by that compressor's own match search, not by a general predictor and its
corrections. Recipes fall from 2-5% to 0.1-0.5% of large streams; archive stores of six held-out release histories end 5-20% smaller with 0.75x the maintenance CPU.**

## Where the redundancy was (raw/census.txt)
- With canonical streams (B8, archive profile) versions share their plaintext, so what each new version adds is its recipe. The general DEFLATE profiles spent 1.1-6.1% of the
  compressed size on it (TypeScript: 0.33 MB a version as priced), and headers of Go and Rust streams were stored whole.
- Nearly all of it is no information: the parse of zlib 4-9, of Node's zlib, of Go to 1.26 and of miniz_oxide is a function of the plaintext and the level.
- ZIP containers were analyzed again in every pass (43 CPU-s for one arriving JAR), and gzip files of several members were not taken at all.
- **The serving default keeps containers raw, and should.** Its prices put an sdist of 1.3 MB at 0.2 s for a whole read; it took 0.4 CPU-s against 5 ms raw. No default changed.

## What was built (zeros3.go, section 16d2)
1. **Exact units** (codec 5): matcher id, the length the first match has to beat, then only the tokens that differ, usually none: 3 bytes for about 25 KB of plaintext. They restart
   from 32 KiB of plaintext like the units before them. A unit no matcher explains keeps the general profiles.
2. **Exact headers**: Go's length-limited and miniz's Huffman construction beside zlib's; two bits of the block byte name the builder.
3. **Search over chains of 4 and 8 bytes** for levels with long chains, equal to the compressor's walk by construction and by test; without it levels 8-9 replayed at half the old speed.
4. **ZIP analysis is kept in the plan cache**, as gzip's was. A hit inflates the entries again and checks the stream's digest.
5. **gzip files of several members** (Alpine packages, eStargz layers), or with bytes after the last, use the segments of the ZIP representation; no new format.

Store feature `dflexact`, raised before the first such record and negotiated for transfers. gzip recipes carry the tag `X` before their seek index, ZIP recipes flag bit 2. The pin refuses such a
store and leaves it unchanged; pin stores read as before (raw/oldreader.txt).

## Held-out set (code/HOLDOUT.md, committed before the fetch, nothing changed after it)
| recipe, % of stream | pin | new | | recipe | pin | new |
|---|---|---|---|---|---|---|
| aiohttp sdists (CPython) | 1.53 | **0.10** | | lodash (npm, 2019-21) | 2.53 | **0.70** |
| GitHub CLI (goreleaser) | 4.42 | **0.22** | | metrics-server layers | 3.33 | **0.82** |
| ripgrep (GNU gzip) | 2.19 | **0.24** | | viper module ZIPs (small files) | 5.33 | **1.14** |
| pydantic-core wheels (maturin) | 2.33 | **0.30** | | commons-lang3 JARs (small files) | 3.20 | **1.61** |
| rustix (cargo) | 4.22 | **0.41** | | Serilog packages (.NET), control | 4.46 | 4.45 |
| @babel/standalone (Node.js) | 3.36 | **0.44** | | | | |

**Missed:** eight of eleven were expected under 0.5%; six are. What is left is headers of blocks over 64 KiB, kept so that ranges can restart, and about 20 bytes per ZIP member.

| life cycle, archive profile, one run per arm | logical MB | end MB | mean | maintenance CPU | whole reads, CPU |
|---|---|---|---|---|---|
| babel, 5 releases | 23.7 | 6.51 to 5.87 (**0.90**) | 0.90 | **0.67** | **0.55** |
| aiohttp, 5 | 37.7 | 8.30 to 7.90 (**0.95**) | 0.94 | 0.83 | **0.60** |
| GitHub CLI, 3 | 39.1 | 17.91 to 15.95 (**0.89**) | 0.91 | 1.01 | 1.04 |
| rustix, 5 | 1.9 | 0.71 to 0.57 (**0.80**) | 0.76 | 0.90 | 0.89 |
| pydantic-core, 4 | 8.4 | 4.19 to 3.96 (**0.95**) | 0.95 | **0.64** | 1.05 |
| commons-lang3, 4 | 2.6 | 1.23 to 1.17 (**0.95**) | 0.97 | **0.55** | 0.73 |

- Geometric means: end 0.91, mean 0.91, CPU 0.75, whole reads 0.78. Development histories (setuptools, prettier, Guava, ruff): 0.90, 0.88, 0.78, 0.80.
- Cold reads (raw/reads.txt, two rounds): babel 4 KiB p50 6.2 to 4.0 ms, 1 MiB 129 to 78 ms; pydantic-core level. Raw stays far faster: this is for archives.
- Written bytes level (+1.6% at most). Every object read back exactly, `verify -deep` clean.

## Found on the way
- Go drops matches that its buffer has just moved past, so for a while it reaches less than 32 KiB back. Without that rule every Go stream had a few exceptions.
- All 27 levels of four real compressors are rebuilt byte for byte from the plaintext alone (TestDF174GoldenCompressors).

## Limits
- No matcher for .NET's zlib, zlib-ng, libdeflate, zopfli, and Go from 1.27 or klauspost/compress, whose tables depend on earlier tokens: they keep the general profiles. As builders move to
  Go 1.27, new OCI layers lose this gain. zstd is unchanged; so are xz and bzip2, which nothing replays.
- Level 9 costs as much to replay as to write; rebuilding is 0.2-0.4 us of CPU per compressed byte.
- commons-lang3 3.17.0 and further Docker Hub images could not be fetched (rate limits); the set has four releases of it. One host; single runs per arm, both at once.
- `TestB10SpliceRefusals` expected a nested gzip file of two members to be refused; it now expects it to be decoded. The rest of the test is unchanged.
- Tests: raw/tests.txt.
