# MA2402: use compact slots only under actual admission pressure

MA2398 showed that narrower retained slots prevented two index builds at 36 MiB but unconditional packing was slower at unconstrained 96 MiB. Compare four arms on the exact engine and both working sets: stock, always compact, compact only when it avoids any current eviction, and compact only under pressure when the borrowed floor can actually fit it. The decision runs under the pool lock on a cache miss, before eviction; ready cached indexes are reused without changing their layout. Count actual selected layout on fresh builds. Preserve original home slots, tags, offsets, lookup order, deterministic envelopes, and independent verification. Test the central 36 MiB band three times and endpoint controls twice. This is a policy experiment, not a default change.


## Result

Fifty-six fresh optimize processes passed, with equal authority hashes, applies, surviving bytes and deep verification. Admission-guard coverage also passed. At 96 MiB both adaptive arms selected zero compact builds and had the same three builds/five hits as stock for both families. At 24 MiB neither reduced builds; the looser borrowed-floor rule nevertheless packed most builds.

At 36 MiB zstd-source, avoiding an eviction outright packed only one construction and cut builds from 6 to 5 (3 paired runs, CPU −10.7%, allocation −8.8%, sampled RSS +4.3%). Always compact cut two builds there, allocation −19.2%, and CPU −11.6% in this run. The broader floor rule saved one build for both histories; it packed more than the strict rule and did not reliably improve CPU outside the zstd middle band. On the generated 36 MiB workload the strict rule never packed and did not help. No policy was selected as a default.

A follow-up should determine whether the exact eviction sequence would retain an *anchor* (not merely whether the pair fits) and test an independent width/workload before shipping. Raw log recovery: `base64 -d raw/native.log.gz.b64 | gzip -dc >raw/native.log`; verify using `raw/native.sha256`, then run `python3 ma2402/analyze.py`.
