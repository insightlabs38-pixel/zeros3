# LR358: P+D grouping passes the development transfer gate narrowly

128 native sequence replays and 17,808 exact optimizer-cache reads. Identical 32 KiB group caps and index fields, native stored frame fallback for ungrouped or singleton members. Order learned from scoped first touch; later reads measured separately, with two native timing brackets. New loose writes are not counted as packed reads. Native warm CPU and fixed P+D/256 KiB arm:

| Family | Native → P+D ext4 | Native → P+D warm CPU µs | Decoded cache peak |
|---|---:|---:|---:|
| Babel | 98,304 → 86,016 (−12.5%) | 49–120 → 80–81 | 31 KiB |
| Svelte | 208,896 → 188,416 (−9.8%) | 213–232 → 280–310 | 65 KiB |
| TypeBox | 864,256 → 716,800 (−17.1%) | 2,337–2,583 → 1,720–1,752 | 242 KiB |
| Vue core | 692,224 → 622,592 (−10.1%) | 76–81 → 137 | 56 KiB |

Three families narrowly clear >10% at ≤2x warm CPU; TypeBox is the strongest, not “all grouped.” Svelte and Vue are sensitive to the entry mix and seven warmed Vue reads make timing evidence narrow. This is a development screen at one acquisition, not a preset or deployable change. Preregistered LR359 tests the strongest fixed P+D choice on separately sourced npm histories and SPDX with no tuning. Do not call these an engine wall-time or latency result.
