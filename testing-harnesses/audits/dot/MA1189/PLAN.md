# MA1189: attribute the peer eviction and test conservative disk admission

LR447's single verified oversized range displaced a recurring peer at
each budget. Split actual persistent writes into foreground-demand,
prefetch and scan-seed work by observing the existing code path.
Prototype only a conservative prefetch constraint: preserve ordinary
RAM prefetch and existing disk hits, but do not insert a prefetched
range whose estimated page bytes exceed free cache charge. This is a
test, not a guarantee about physical occupancy or a blanket cache
policy. Demand, integrity checks, retries and seed behavior stay stock.
Repeat the scan after reopening so improved peer availability cannot
hide extra cost on recurrent ranges. Hold if that trade is material.
