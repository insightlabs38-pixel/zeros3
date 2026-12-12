# MA1843: Native cold LZRC dictionary coverage under the same sealed input

Pinned DF79. Three rotations per fixture and variant, each from the same
closed copy after ordinary retention cleanup. Both stock small records and
overlapping Go-source windows retained one native cold dictionary and
copied 380 stored LZRC records with matched output bytes and full retained
encoded-payload digests. All 54 signed post-reopen whole reads matched.

| Fixture / variant | Total allocated | Whole repack median | Coverage check median |
|---|---:|---:|---:|
| Stock, incumbent | 33.54 MB | 91.2 ms | 22.6 ms |
| Stock, bitmap + early exit | 23.41 MB | 82.8 ms | 18.7 ms |
| Stock, exact-window table | 29.77 MB | 85.0 ms | 25.1 ms |
| Go source-derived, incumbent | 1,931.77 MB | 742.7 ms | 708.9 ms |
| Go source-derived, bitmap + early exit | 29.69 MB | 181.7 ms | 148.0 ms |
| Go source-derived, exact-window table | 30.41 MB | 69.0 ms | 36.1 ms |

The allocation pathology is not just a helper effect. It is specific to
coverage with highly repeated source windows. Bitmap avoids duplicate
position accumulation; an exact-window table also avoids repeatedly
walking all equal positions. The extra table costs the stock lane more
than bitmap. Neither variant skips source verification or trusts a hash
as proof of matching content. These are total allocated bytes, not RSS,
and elapsed values are fixture-specific. Test grouping without a second
full lookup table before selecting the faster variant.

Reproduce from DF79, the MA1837 prototype generators, this Go test and
launcher, and the LR596 corpus. The timing marker only wraps liveCovered.
