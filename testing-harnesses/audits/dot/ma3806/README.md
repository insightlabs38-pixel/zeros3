# MA3806: verify avoidable CARv2 first-index work

Exact native v1/v2 header, late-body, whole and trailer/cross-boundary
controls passed in ordinary and race on 31 and 1,537 refs. Keep
index deferral distinct from sparse offset fences and cached v1 size.

On 1,537-ref v2, with the parsed table preloaded but the derived
index still cold, stock header-only reads allocated 527,544 bytes.
Lazy index alone needed 12,512 bytes; combining it with the
sparse geometry needed 224 bytes (five exact pairs). Late body
reads in that same state fell from 541,624 to 2,528 bytes.
Index-only reads retained most work: 539,832 to 515,240 bytes and
2/5 elapsed wins for the combination. These are in-memory native
fixtures, not a claim about repeated already-index-hot reads.
MA3808 checks public fixtures; MA3834 checks actual memo residency;
MA3836 compares a stateless width calculation and explicitly warmed indexes.
