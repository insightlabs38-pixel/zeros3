# MA4502: immutable Vortex base plus separate exact tail lowers retained allocation
The same typed 256-row append is represented as a new version of one Vortex object or as the existing immutable base plus one new tail object. These are actual pristine ZeroS3 CDC stores on ext4. All signed current reads matched before and after historical prune + normal GC, and opened-store deep verification passed ordinary and race. Allocation counters matched.

| Layout | Base allocated | After append retained | After prune + normal GC |
|---|---:|---:|---:|
| Monolith | 1,695,744 | 3,579,904 | 1,912,832 |
| Immutable base + tail | 1,695,744 | 1,908,736 | 1,908,736 |

The two-object layout cuts retained allocation by 1,671,168 bytes (46.7%). After ordinary GC erases monolith history, the advantage is one 4-KiB block. The same exact logical query over the two files in LR1098 pays three additional HTTP requests and more bytes on each observed projection, so use this comparison only when historical retention matters. No server feature or default changed.
