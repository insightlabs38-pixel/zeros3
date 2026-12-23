# 174: Native append retained-digest string slab

Independent DF143 engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a (owner f668c49236441474132e17cf0bc7d65d3a42db9d). DF143 rewrites the manifest per appended piece; each retained chunk digest is individually hex-encoded into an allocated string. The manifest references already share one bounded lifetime. Encode digest text into an immutable string using a pre-sized standard-library strings.Builder and a stack scratch row, then slice it into the same exact 64-character digests. Zero retained chunks return immediately. No change to manifest format, append publication, admission, hash verification, or retention semantics. This is a native allocation improvement, not a solution for linear manifest write amplification.

Three reference variants at 5–16384 rows, actual hex conversion and output refs: individual encoding; one hex.EncodeToString; stack scratch + builder. At 4096 rows, allocation 630784→368640 B and 8193→2 allocations per conversion; at 16384, 2498560→1449984 B and 32769→2 allocations. Reference timing noisy at small rows; use native panel for acceptance.

Actual native appendObject of initial 1/8/24MiB, then 128 variable small appends per store, two rotations of each arm across actual CLDR/CRD corpus and held-out generated ZeroS3 ELF. Four observations per size and arm; every resulting store closed, reopened, read as complete data against exact SHA, and native Verify(true). The only measured interval is append sequence after initial root and runtime GC. Medians:

| Family | Initial size | Initial chunks | Allocations stock→builder | Allocated bytes stock→builder | Wall ms stock→builder |
|---|---:|---:|---:|---:|---:|
| CLDR/CRD | 1MiB | 5 |18222→14003|3.82→3.72M|7.39→10.21|
| CLDR/CRD | 8MiB |36|26260→14002|3.50→2.99M|6.47→5.83|
| CLDR/CRD |24MiB|108|44419→14002|6.14→5.22M|7.19→8.45|
| ELF |1MiB|13|20030→13995|3.49→3.20M|5.98→6.75|
| ELF |8MiB|95|41073→14003|5.64→5.16M|7.92→11.19|
| ELF |24MiB|286|89886→13986|11.85→9.63M|18.39→12.26|

All 48 interleaved native lanes pass. Actual allocations fall 23–84%; bytes fall 3–19%. Mixed wall times (host outliers, short intervals); no universal latency claim. Simple entire hex string variant also reduces allocation count but not allocated bytes, so it is superseded by builder. Exact producer identity and independent patch replay pass, native blob f0f1716c4c2c1902ff5cf2a488e9a2aeaf23732d. Separate concurrent independent streams test included. Standalone tests do not install the owner's G1 retire-all hook; no claim of G1 coverage. No full gate or cumulative integration.

Accepted independently: the race-instrumented four-stream test (one initial root and 32 appended pieces per stream) passed, including exact reopened data and deep verification. Source-map/producer identity and byte-identical patch replay pass. No persistent representation or ownership change.
