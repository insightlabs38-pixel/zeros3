# MA1010: qualify exact bounded compact executable replay metadata

Optional standalone patch on integrated DF65/66. Includes MA994's removal of the discarded ordered roster and the selected two-thirds exact flat lookup. Same full 32-bit key, exact 64-bit reconstructed address, 96-probe cap and stock parser/map fallback. Small tables and address spans beyond 4 GiB stay stock. Original cache charge, limit, build/archive format, descriptor semantics, and bytes are unchanged.

On four stock ELF/PE tools the clean layout was selected, roster matched every required key/address, and 144 native signed reads and four native whole reads matched exact originals. Zero hash, absent key, small and wide fallback controls passed, as did legacy restart edges, scoped race, producer identity, DF64 descriptor, zero-fuzz patch replay and both standalone Linux architectures.

MA1006 measured same-charge heap reductions in its twenty-root diagnostic; no timing or artificial-cache-budget improvement is claimed for this qualification. This is an alternative to the MA994-only path, not a patch to apply on top of MA1002 without resolving the shared change and regenerating the producer stamp. No production branch updated.
