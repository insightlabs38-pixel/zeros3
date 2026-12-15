# MA3794: stop cloning the executable just to append its unit table

DF109's encoder knows the normalized executable slice, then appends
the unit table to its exactly sized backing before writing it. This
can clone the entire executable to add a comparatively small table.
Write the two slices to the same digest and temporary body in order,
preserving the byte stream, offsets, short-write behavior and cleanup.

Price actual canonical construction on the installed native Go
compiler and a genuine Go PE binary. Verify the representation and
component identities, canonical body digest and full original
replay through the real decoder. Measure Go allocation and time
separately; do not claim less staged wire/disk traffic, a format
change, or a change to executable placement.
