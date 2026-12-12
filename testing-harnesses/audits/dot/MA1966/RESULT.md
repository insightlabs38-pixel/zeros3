# MA1966: Detach heavily deduplicated plans before holding two

Once a verified occurrence array has collapsed, copy the concise
unique plan only when original capacity is at least 65,536 and at
least four times the unique length. This preserves digest and
length order. Five pairs use two 524,288-row plans; sample live Go
heap after forced GC while both plans are deliberately held.

| Distribution | Stock / detached pair live MB | Stock / detached allocated MB |
|---|---:|---:|
| Unique | 37.75 / 37.75 | 37.75 / 37.75 |
| Four repeats | 37.75 / 9.44 | 37.75 / 47.19 |
| Sixteen repeats | 37.75 / 2.36 | 37.75 / 40.11 |
| Four hot digests | 37.75 / negligible | 37.75 / 37.75 |

The brief extra copy increases cumulative allocation for
moderate repetition; post-collection retention is the benefit.
This is not a peak-RSS or physical-storage claim. Apply only to
owned verified snapshot plans, not the generic in-place sort API.
