# MA3028 · Standalone short-catalog scratch selection

[sealed-df9293-bounded-catalog-scratch.patch](sealed-df9293-bounded-catalog-scratch.patch)
applies to pinned DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`.
It supersedes MA3002, rather than stacking its generated stamp.
Use a 64 KiB+1 scan buffer only if the short catalog's memoized
frames are all known and small. Wider, mixed, larger or uncached
catalogs keep 256 KiB. Memo size chooses memory only; every
descriptor or page is freshly verified under the previous limits.

MA3025 saved ~185–197 KB per small warm catalog scan. It avoided
the per-descriptor selector's mixed double allocation. All 108
native scan comparisons, 12 signed queries, and damage checks
matched. No broad CPU claim from noisy large cases.

All 14 normal and 14 race groups passed, including eight
selector cases, 30 bounded-hash cases, same-ID replacement,
page corruption and DF92/93 integration. Exact reapply,
unchanged producer closure and both Linux builds passed.
