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
