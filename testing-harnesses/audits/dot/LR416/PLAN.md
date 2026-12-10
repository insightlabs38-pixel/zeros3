# LR416: sparse exact SST prefix geometry (staged)

LR415 found wide typed memo evidence but two dense prefixes retain 131,088 B per 8,192-block recipe. Sample immutable byte and record prefixes every 32 or 64 blocks, binary-search the mark, then advance to the precise block. Check every block edge against the full vectors, plus packed native range bytes/fetches. Compare uncached seek geometry with already reused typed metadata, dense retained prefixes, and sparse retained prefixes. Do not default a sidecar just because it is smaller.
