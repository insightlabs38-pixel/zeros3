# LR132 complete: charge ownership before broadening remote range coalescing

Read the full [WaRP](https://arxiv.org/abs/2610.29689),
[LayoutBench](https://arxiv.org/abs/2607.28880),
[Oasis](https://arxiv.org/abs/2608.02268), and
[ACOS](https://www.usenix.org/conference/fast26/presentation/baron).
See SOURCES.md for where their ideas transfer and where they do not.

**672 exact native cells**: seven policies, two shaped links, one/four GET
slots, three orders, six modeled request sequences and two holds using
12 actual ZeroS3 files laid out in a bundle with its native trailer.
Ran real cache and ranged GET paths through a local fake HTTP transport;
responses are byte-checked and native records additionally SHA-256 checked.
No real cloud, shared-link throughput, or production pricing is claimed.

**Best narrow change: charge only newly owned pages.** In the warm-first
case with 382 preloaded pages and four fast slots, existing accounting
admitted 2 pages vs 22; exact-ownership policy reduced **21→11 GETs** and
**80.1→12.2 ms** at the same 360,448 transferred bytes. With one slow slot
the corresponding result was 406.3→223.7 ms. The same change left mostly
cached, dense held-out and sparse cells effectively unchanged. An oversize
earlier range should not suppress later affordable ranges.

**Do not broaden coalescing by default:** On native pack joins, unconditional
same-object grouping reduced **12→1 GET** and 51.9→17.5 ms at one fast slot,
but transferred **108→141 pages**. At four slow slots, the same policy
slowed **90.5→210.5 ms**. The stock plan's parallel short GETs can beat
one large merged GET. A capped prefix sped the synthetic oversized case
(36→31 GET, 186.0→121.2 ms), but badly hurt mixed native bundles
(13.5→74.7 ms at four fast slots; 82.7→459.0 ms at four slow slots).
Keep both prototypes separate from the narrow accounting change.

The bounded two-metric partition method had useful pockets, but without
a byte penalty it turned sparse fast/serial from 22 to 12 GETs while
fetching 342 rather than 22 pages for only 85.6→79.6 ms. Explicit byte cost
avoided this and usually approached local greedy behavior. Differences
between a planned span and native cache-fragmented requests also matter.
**No default promoted in LR132**. MA200 independently qualifies the
narrow owner-reservation and skip-over-budget change with concurrent
pending-page controls.
