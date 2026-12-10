# DF68 · S3 response serialization

**Baseline:** `research/next` 097a411a (DF65_DF66_INTEGRATED). **Candidate engine:** `zeros3.go` sha256 68073412… at dc146faa
(unchanged through READY). The change is response-only. Wire bytes, headers, status and error ordering are identical. No format,
storage, auth or routing change.

## Cost map (1000-key ListObjectsV2 handler, pprof, raw/profiles.txt)
On the baseline, `encoding/xml` reflection, `time.Format`, the quoted-ETag concatenation and the row structs took ≈48% of the
handler. Manifest creation-time reads (`manifestCreatedAt`) took ≈47%, and those are out of scope (D68-L). The encoder wrote a
~224 KB page in 56 `Write` calls, through a 4 KiB bufio, and allocated about 2 objects per row. Error bodies went through the
same reflective path. On GET/HEAD, `writeObjectHeaders` used `time.Format(http.TimeFormat)` and built three strings.

## Changes (zeros3.go)
- **Section 9c, direct XML response encoding.** Every S3 XML body is appended into one buffer, then written with one `Write`
  after every check that can fail.
  - `xmlAppendText` reproduces encoding/xml's text escaping byte for byte: `&#34; &#39; &amp; &lt; &gt; &#x9; &#xA; &#xD;`, with
    U+FFFD for invalid UTF-8 and non-Char runes. Plain ASCII takes a table fast path.
  - The response structs stay the schema, and each gets an `appendXML`: error, ListBuckets, Location, DeleteResult, CopyObject,
    CopyPart (now a named type), Initiate, Complete, ListParts and ListMultipartUploads.
- **ListObjectsV2 appends rows straight from the namespace page**, with no row structs, ISO time strings or quoted-ETag strings.
  - URL-form keys are percent-encoded in place.
  - The buffer is pre-sized, with an eighth of each key as escape headroom.
  - A manifest error still discards the page and returns InternalError before any status is written.
- **`writeObjectHeaders` (GET/HEAD)** puts the quoted ETag, the length and an `appendHTTPDate` value into one string.
- **One ISO-8601 formatter.** `iso8601` now goes through `appendISO8601`, and `writeXML` takes `xmlResponse`, not `any`.
- **Generated data.** The source map and `rgProducerSource` were regenerated; the producer sums are unchanged.

## Evidence (raw/ab-final.txt vs raw/aa-incumbent.txt; interleaved, 5 rounds, medians, same host)
| benchmark | B/A time | A/A | allocs/op | B/op |
|---|---|---|---|---|
| LIST 1000 handler / url-form | **0.622 / 0.589** | 0.980 / 1.015 | 6047 → 4024 / 8191 → 4025 | 903 → 898 KB / 1015 → 898 KB |
| LIST 100 handler | **0.589** | 0.969 | 645 → 425 | 101 → 95 KB |
| LIST 1000, signed in-process (DF57Engine) | **0.587** | 1.002 | 6076 → 4047 | 1540 → 1065 KB |
| LIST 1000 over loopback HTTP / url-form | **0.572 / 0.541** | 0.956 / 0.970 | 6197 → 4122 | ≈ |
| empty page / error body (handler) | **0.230 / 0.122** | 0.925 / 0.870 | 19 → 10 / 10 → 3 | 5.1 → 1.0 / 4.6 → 0.5 KB |
| grouped page (handler) / LIST 100 over loopback | **0.645 / 0.709** | 0.964 / 0.900 | 75 → 59 / 738 → 513 | 8.0 → 3.7 / 110 → 104 KB |
| loopback empty / grouped (no claim: inside A/A) | 0.912 / 0.885 | 0.975 / 0.884 | 102 → 94 / 158 → 143 | 13.5 → 9.3 / 16.3 → 12.1 KB |
| HEAD / GET 4 KiB (signed) | 0.916 / 0.924 | 0.958 / 1.027 | 23 → 21 / 22 → 20 | ≈ |

- **Write calls.** A 1000-key page now takes 1 `Write` instead of 56, and a 100-key page 1 instead of 7. Response bytes are
  identical (the `resp-bytes`/`writes` metrics of BenchmarkDF68/handler).
- **Tail (raw/tail.txt).** Sequential loopback LIST/1000 p99 fell from 5.4–5.5 to 3.0–3.6 ms. With four concurrent clients, p99
  fell from 10.6–12.7 to 8.1–9.8 ms and time per request is 0.66–0.84×.
- **Encoder CPU.** Per 1000-key page it fell from ≈1.28 to ≈0.18 ms. `manifestCreatedAt` is now 84% of the handler.
- **Header component.** `writeObjectHeaders` went from 425–489 to 319–337 ns and from 6 to 4 allocations. The HEAD/GET whole-request
  differences are only at the A/A noise floor, so only the allocation and component gains are claimed.
- **Variants rejected (IDEAS).**
  - Pooled LIST buffer: wire/1000 1.04× against an A/A of 0.96×.
  - SWAR escape scan: ≈1% of LIST.
  - Content-Length on large bodies: a header change.
  - Bounded streaming body.
- **Audit and book.** MA304/MA305/MA306 (audit/dot) found an EscapeText+bufio writer ~3× faster at the component level and
  0.65–0.73× on whole signed LIST. They were revalidated by re-implementation, not merged. This writer adds its own escaper, a single
  write, and no row materialisation.
  - Perf-book §8.3 (one sized block instead of many small allocations) is applied in the LIST buffer.
  - §10.4 (multiple tests, single branch) was screened as SWAR (D68-S).
  - No CPU PMU is available (D68-E).

## Qualification (final engine)
- **Differential (`zeros3_df68_test.go`).**
  - Escaping: every byte value, the boundary runes and 20k random strings against `xml.Marshal`.
  - Every `appendXML` against `xml.Header` + `Encoder.Encode`, on 3000 random values per type.
  - `appendISO8601` and `appendHTTPDate` against `time.Format`, on 20k times, including years outside 0–9999.
  - `writeObjectHeaders` against the verbatim prior function.
  - LIST against a verbatim copy of the prior handler (`df68IncumbentListObjectsV2`), comparing status, headers and bytes. It runs
    on 300 keys with markup, controls, invalid UTF-8, Unicode and 800-byte keys. It covers url/raw form, delimiters, prefixes,
    max-keys 0/1/−1, bad and foreign tokens, an unknown bucket, and 60 random full pagination walks. A manifest-verification
    failure at the first, middle and last row is also compared.
- **Fuzz.** `FuzzDF68XMLText` ran ≈1.33M execs and was clean (raw/fuzz.txt).
- **Focused families (raw/qual.txt).** 604 tests over List/Multipart/Copy/Delete/Bucket/Location/Head/Header/Presign/
  Conditional/Remote/Sync/Replication/vectors/DF57/DF66/DF68: 591 pass, 13 skip, 0 fail.
- **Vectors.** `validate.sh vectors` (golden client vectors, wire shapes) passed (raw/vectors.txt).
- **Race.** Targeted `-race` passed 70 tests with no race reported (raw/race.txt).
- **Fast and standalone.** `validate.sh fast` passed: maps, then 1829 pass, 258 skip, 0 failing (raw/fast.*). The standalone
  `zeros3.go` + go.mod `CGO_ENABLED=0` build succeeded with no non-standard dependencies.
- **Not run.** Authority, root-qualify and client lanes: no durability, authority, format or concurrency contract changed. The
  DF64 prior failures (B4, FB03, Q60-1) do not touch this code and were not reopened.

## Reproduce
```
go test -run 'DF68' .                                   # differential
go test -run '^$' -bench 'DF68' -benchmem .              # zeros3_df68_bench_test.go builds on the baseline as well
testing-harnesses/deep-frontier/DF57/code/ab.sh A.test B.test 5 'DF68|DF57Engine/(list|head)$|DF57Engine/get/4KiB$' 1s
```
