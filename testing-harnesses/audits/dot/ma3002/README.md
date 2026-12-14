# MA3002 · Standalone exact snapshot catalog reuse

Apply [sealed-df9293-catalog-scratch.patch](sealed-df9293-catalog-scratch.patch)
to DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`.
It shares the already validated immutable root table with its
memo, and reuses private scratch for exact descriptor and page
hashing. Each independent scan still reopens and proves its
inputs. The original upper bound, page slice and memo cap remain.
No layout, response schema or persistent format changes.

MA2999 measured warm page-scratch allocation −20% and legacy cold
allocation −8%. MA3000 measured another 89–91% lower warm
allocation compared with page-only reuse. Both lanes were exact;
no bulk catalog CPU claim relies on noisy A/A.

All 13 focused tests and their race equivalents passed, including
same-ID replacement and real page damage, legacy/paged stats,
DF92/93 integration and 30 descriptor hash/limit cases. Exact
patch reapply, unchanged producer closures and Linux amd64/arm64
builds passed. This is independent of the DF93 reachability
portfolio, not a patch to stack after a separate source stamp.
