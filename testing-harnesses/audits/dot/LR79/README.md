# LR79 complete: removing duplicate pack digests buys space, but spends recovery work

**LR79_PARTIAL, no format change.** Authenticated index identity is viable in a bounded raw/independent-DEFLATE projection. It is materially useful only in the smaller tested records, and production rank/durability/format transitions remain unqualified.

| Fixture record size | Thin logical bytes saved, across four inputs | Charged 32-row paged bytes saved |
|---:|---:|---:|
| 64 B | 20.0–21.1% | 16.9–17.8% |
| 256 B | 9.1–12.5% | 7.7–10.5% |
| 768 B | 3.7–6.8% | 3.1–5.7% |
| 4096 B | 0.8–2.0% | 0.6–1.7% |

The thin projection removes exactly 32 B per physical record; paged charges page digests and 4 B/rank. For the 512-record 64-B ZeroS3 source fixture, verified native pack was 80,163 B, full projection 80,131 B, thin 63,747 B, and paged 66,307 B. Full/thin flushed files allocated 81,920/65,536 B, excluding auxiliary charges. Stock verification and output reads use the same payload bytes. There is no device-throughput claim.

**Read cost.** The same fixture's 64 warm points used 64 calls; record bytes fell 6,726→4,678 B. With no index retained, full-index baseline used 128 calls / 1,710,662 B. Authenticated 32-row pages used 192 / 143,942 B with a cold root and 128 / 111,174 B with a retained root. This is a comparison against the modeled full-index load, not against ZeroS3's deployed locator. The page experiment already knows the ordinal; a production lookup still needs its exact checked rank mapping.

**Recovery cost.** Without retained per-record digests, a lost whole index requires decoding and hashing all logical payloads rather than extracting header identities. Reconstruction must match the independently expected index hash; header extraction does not itself verify a full-format payload. Single-page parity is a narrower tradeoff: 32-row pages plus one XOR page per eight paid 3,328 B in that fixture, shrinking the savings to 13.1%. It recovered each individual missing page with at most 8 reads / 13,312 B and no payload decoding. Big parity pages can consume nearly the entire saving (256-row fixture charged 13,312 B). The one-page method cannot cover whole-index or multi-page-per-stripe loss.

**Evidence.** Four source families and four sizes; 256 expanded layout/page/family fixtures held 131,056 restored records and 32,768 exact read checks, excluding repeats from the parity runs. 64 repair fixtures verified 480 one-page repairs. SHA-256 remains whole, and the root is assumed independently trusted. Supporting dictionaries, native, remote indexes, old readers, crash publication and cold production locator behavior would be required before an experimental on-disk switch.
