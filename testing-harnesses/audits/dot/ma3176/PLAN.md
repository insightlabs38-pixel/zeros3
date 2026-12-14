# MA3176 · Explain the packed-reader allocation in an actual optimizer source

MA3163's full-rate profile attributed about 62 MB of a 95 MB Go allocation
interval to packed reads on prefetch workers. That profile alone cannot
tell which codecs are present or which reads recur. Capture exactly
the same stored curl authority delta and two byte-exact materializations,
but trace real checked record occurrences, logical and stored sizes,
codec, and distinct record/location identity. Keep raw aliases separate
from codecs with independent decoded output. Report bounded per-request
reuse sensitivity at 8/12/16 MiB on the observed successful completion
sequence, explicitly not a cache-hit promise (in-flight order and
admission differ). Do not tune a pool until the codec and repetition
evidence identifies which lever is relevant. No production change.
