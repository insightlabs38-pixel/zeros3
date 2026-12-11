# MA1204: reuse failed persistent-page probe scratch within one fill

A miss in an existing sparse cache file currently allocates the same
page-plus-trailer buffer as a hit and discards it. Reuse only failed
probe scratch within the synchronous probe batch, give ownership to a
successful result, and keep exact files, CRC/invalidation, lookup order
and later network-fill code. No stale missing-slot shortcut, shared pool
or added reads. Seed an interior sparse subset, restart, replay real
signed full and warm range reads under paired controls. Check hit
ownership, short last slots and an off control explicitly.
