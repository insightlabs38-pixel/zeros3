# MA3034 · Separate byte scratch and typed-reader wins in bundle manifests

After the shared record planner, incoming binary manifests
still become owned text digest arrays solely to append them
back as binary rows. Use the existing verified binary decoder
for that path, retaining exact framing hash, CRC, UUID, total,
bounds and error attribution. Separately, reuse scratch only
for manifests at most 64 KiB, because callbacks may borrow
only for the duration of the call; leave large records on the
original bounded read. Compare baseline, each change alone,
both, and A/A. Verify whole bundles and delta base behavior
and run actual import/restore lifecycle before promoting.
