# MA4088: remove model range output copies without changing source reads

Pinned real BF16 tensor bytes in four separate representation
shapes. Five rotated ordinary rounds, each reports a 12-repeat
direct-reader batch of the same eight ranges. Includes empty,
small unaligned, window crossings, wide and EOF-adjacent ranges.

| Representation | Stock allocated | Both copy changes | Identical source reads per batch | Paired elapsed wins |
|---|---:|---:|---:|---:|
| Copy | 25,497,936 B | 12,762,192 B | 84 | 5/5 |
| Planes | 51,028,592 B | 28,805,152 B | 288 | 5/5 |
| XOR planes | 63,778,832 B | 41,555,296 B | 432 | 5/5 |
| Mixed metadata + planes | 51,020,016 B | 41,531,920 B | 312 | 4/5 |

Source IDs/offsets/lengths and charged bytes/steps/metadata remained
identical to stock for all direct responses under ordinary and race. In mixed form the
sole-operation rule does not apply; alignment supplies that gain.
On XOR the aligned-output-only latency median was better than both,
so timing improvements are not assumed additive. No claim about
disk I/O, process peak heap or signed throughput. MA4116 will qualify
the clean combined range-only patch independently on a native signed
model with a verified retained base.
