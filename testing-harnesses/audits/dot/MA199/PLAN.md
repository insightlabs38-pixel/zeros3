# MA199: Native locator merge cursor staging

Check if a sequential run cursor allocates a scratch row per digest. Compare
stock ReadFull, cursor-owned scratch, and borrowed reader slices. Keep
row checksums, index bounds, exact digest order, duplicate ordering and
I/O errors. Independently check a borrowed writer window before considering
that change. Test isolated native 1M/4M scans and real ext4 locator merges;
every emitted native byte must match the stock merge SHA-256. Verify
drop/retire semantics and the affected native race suite before selection.
