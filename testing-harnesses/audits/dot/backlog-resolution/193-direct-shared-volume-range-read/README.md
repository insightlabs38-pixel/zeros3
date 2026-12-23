# 193: Direct destination reads and sparse overlay rerouting

Independent DF143 follow-through of 191. Actual native CDC source object plus fixed and sparse-overlay volumes, same two real 16MiB families and 249 distinct edited blocks. Reference reader tries four arms: native fixed volume; existing copy-return source range adapter; direct callback into destination with the exact existing verified eachServed path; adaptive whole requested source-window read and patch the changed native blocks afterward when nonzero changed coverage is <=25%, otherwise direct selective reads. For a single block, direct selective reads avoid fetching source if fully replaced. No source proof/check removed. Logical source chunk geometry calculated outside measured code. This is in-process reference composition, not an accepted native volume map format.

Same exact warmed random4KiB and sequential512KiB request sets, two rotations across four arms, every byte checked, whole reference and native volume exact after reopen, native deep verify. Median actual wall / allocated bytes in selected arms:

| Family / mode | Fixed | Copy reference | Direct reference | Adaptive whole reference |
|---|---:|---:|---:|---:|
|CLDR random4KiB|32.53ms /7.21MB|55.37/41.32|20.66/17.58|20.66/16.94|
|ELF random4KiB|42.84/6.62|85.40/39.53|19.19/13.39|20.98/12.84|
|CLDR seq512KiB|100.02/9.02|62.63/78.78|326.66/19.32|23.22/2.04|
|ELF seq512KiB|87.99/8.99|45.02/85.35|31.60/20.50|24.27/1.48|

The CLDR direct sequential timing includes a large second-rotation host outlier (37.84/615.49ms); do not infer a universal direct throughput effect. Adaptive whole sequential is consistently fast across both rotations, 4.31x/3.63x median vs fixed and transient allocated bytes -77.4/-83.6%. Its nominal complete CDC source chunk geometry relative to requested bytes falls from4.73→1.46x and2.85→1.22x CLDR/ELF versus repeatedly reading separate unchanged spans. This is a useful exact alternative to the huge intermediate buffers found in191. Warm random direct reads improve measured wall but still allocate more than fixed and source geometry is 31–58x; actual cold/remote overfetch must be priced separately, not inferred as physical I/O.

Held as a stronger read-side design for a future native typed extent volume. Realistic sequential storage sharing may not require the buffer/write cost feared in191; adaptive whole verified source ranges plus native sparse change patches preserve exact bytes. Need new native immutable base and extent-map lifetime, generalized change coverage pricing, verified root/node/source binding, actual cold/remote reads, and full native durability before production. Test code preserved, no cumulative.
