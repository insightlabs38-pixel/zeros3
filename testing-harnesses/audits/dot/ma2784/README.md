# MA2784: separate packed selection edits on signed native reads

Root eight actual objects over 1,024 exact archive-derived packed
pieces. Deep verify and four native locator runs before replay.
All 6,144 signed whole/range responses matched; manifest, group
and pack files remained unchanged. Primary location equally
matched eager first choice with live, retired and absent controls.

Separate *untimed* counters per 96 requests:

| Lane | Stock levels visited | Changed path | Levels visited | Verified window hits |
|---|---:|---|---:|---:|
| Default | 27,145 | Lazy CAS | 13,911 | 0 |
| Opt-in windows | 27,145 | Direct primary | 665 | 5,296, unchanged |

Timing gains were smaller and noisy. Default lazy had 1.046× CPU
and 1.027× wall (six/five of eight higher); it does not inherit the
large raw point-read gain. Opt-in direct primary used 0.977× CPU
and 0.946× wall, five of eight lower in each; combined 0.944×/0.940×.
Default primary does no window work and itself varied, making
small wall changes hard to attribute. No whole-service speed
claim, no opt-in policy change. Compare against exact owner and
qualify the two paths independently.
