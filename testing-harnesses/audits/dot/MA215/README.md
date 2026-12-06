# MA215: Keep one continuation token, not two

**EFFECTIVE: select token-only.** Remove the duplicate build of
NextContinuationToken and encode short keys with bounded local scratch,
keeping the byte-exact versioned token and long-key fallback. Signed
payload fixtures are unchanged. No change to authorization or decoding.

Direct parity: five ASCII/Unicode/escaped prefixes, 129 widths and
three encoder controls, 1,935 exact encodes plus round trips. One
encoder call on a 22-byte key allocates 2 → 1 objects and on 100 bytes
3 → 1. Three-byte keys were already 1; long keys use the original
encoder. A truncated response previously called the encoder twice.
No system-wide CPU claim for that small improvement.

**Keep LR141 slabs as a preview.** At the signed endpoint over a
1,000-object deep fixture, slabs changed ~16,159 → 15,195 allocs
but ~2.059 → 2.063 MB cumulative heap. Median ~5.01 → 5.11 ms on
that lane; mixed favorable lanes and medium losses did not support a
default change. The result-slice eager-cap control changes bytes and
timing in both directions; preserve measured code, not as a patch
recommendation. Preview results match exact status, length and body
SHA of every signed GET. No socket-level latency claim.

12,288 signed materialization results and 2,592 signed token results
matched, on old/edited fixture views and multiple page sizes. Pinned
namespace/cursor/Unicode and full producer qualification is independent
of performance. See [reproduction](REPRODUCE.md).

Exact candidate SHA-256 baee80a9c4f6bc360a6c0b6a7c462ced32d909335ccbd069333956cd09c2fcca.
Native large-overlay, pinned signed LIST pagination, lexical keys,
Unicode/XML, and DF45 identity passed under race in 30.621 s.
Standalone build, file vet and zero-fuzz reconstruction passed.
