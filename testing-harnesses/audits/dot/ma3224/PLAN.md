# MA3224: Detached, byte-bounded flat roster capture

Replace whole upload pointers only in a prototype: immutable arena
for copied key/ID strings, compact offsets, and exact initiated time.
Meter both array and arena against 4 MiB before building. This avoids
retaining an upload's old part map and a giant backing string. Preserve
strict compound cursor and projected fields, including non-ASCII keys.
Compare cold sorted-array build and warm list shape on release paths;
the copied arena may lengthen the capture lock, so no mutation wiring
or default until the live mixed comparison passes.
