# MA3461: complete dry delta planning does not inherit the micro speedup
Same real source inventories, exact full-order ranking oracles,
unchanged chosen plans/base IDs/accounted bytes and signed content.
Four interleaved ordinary pairs per family, same warm store, and a
separate normal/race agreement gate.

| Family | Objects | Broad score lists | Whole wall, stock → candidate | Favorable |
|---|---:|---:|---:|---:|
| curl | 120 | 51/120 | 466→455 ms | 3/4 |
| CMake | 33 | 0/33 | 72.0→69.9 ms | 2/4 |

Curl process CPU median 550→540 ms, and allocation 271.25→267.97 MB;
CMake CPU/timing/allocation were mixed. This does not establish a
general whole-planner speedup from the much larger ranking-only
improvement. MA3464 profiles the full dry delta pass for larger costs.
