# MA3393: price one spare pointer slot on the first retained-history touch

DF104 reports warm replay on wide retained namespaces is dominated by
the first history merge per touched key. The ordinary decoder builds
an exact-length pointer slice, so its first append reallocates and
copies that table. A lab-only replay decoder reserves one extra slot;
individual history objects are still independent, so a subsequent
prune does not pin a whole entry arena. Identical stream and fields,
no new format, no change to the ordinary decoder or runtime prune.

Measure full shared opens of actual published checkpoints plus one
ordinary root update per key in dense/small history lanes. Price
allocation and CPU separately; record exact checkpoint adoption and
namespace parity. This is not a design for lazy unchecked histories.

## Result
All four candidate/control geometries matched actual adopted
prefixes and retained history in ordinary and race. At 384 keys,
12 retained versions per key, median whole-open allocation was
15,505,592→15,437,092 B (0.44%) and ~386 fewer allocation calls.
Smaller cases saved fewer bytes. Elapsed results were mixed,
with three of four shape medians slower despite reduced work.
Keep the incumbent. MA3401 samples real reopen CPU by lane before
another decoder change.
