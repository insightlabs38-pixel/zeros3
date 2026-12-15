# MA3668: reuse bounded ZIP entry replay buffers within a request

DF107 sized a plaintext ring from the actual stream, but its
32 KiB minimum and independent 32 KiB feed buffer recur for
every small whole-entry replay. Use exclusive per-entry
borrowed scratch only within the active ZIP read, never across
requests or readers. Limit retained rings to 128 KiB each, no
more slots than existing ZIP workers; leave massive entries
and restarts otherwise unchanged. Reinitialize ring position
before each stream and preserve every byte count, CRC and seek
check. Measure feed-only, ring-only and both against two
stocks on actual wheel layouts plus many-cold-entry and mixed
native controls, with exact whole archives and raced slices.

Keep the original internal zipWrite entry point as the
scratch-free wrapper: the DF107 integrity suite calls it
directly. Only real request traversal passes leased buffers.
