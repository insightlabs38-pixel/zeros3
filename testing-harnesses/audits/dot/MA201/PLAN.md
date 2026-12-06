# MA201: Avoid allocating every unfilled persistent cache slot

Compare stock, global copy-free miss reuse, and a fill-local full-page scratch.
No hit may share storage with a later read. Check width, slot magic, CRC and
miss semantics as before, including sparse and short final slots. Check
five hit rates and one/four callers over real ext4 data, then native memory
fills against cold fake transport, with exact bytes/disk-hit counts and
identical filters across independent executables. Scope qualification to
real native cache restart, span, and cache error handling under race.
