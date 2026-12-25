# MA5042 small observed-ready retirement scratch
Exact DF167 native candidate following 797 actual controlled lifecycle observed all-ready 1/8/64/128 native retirements. Caller-owned eight ready-key slots, with one bounded exact-map-capacity allocation only after ninth ready entry and when total map ≤128; wide maps use normal append, never preallocate all entries on sparse geometry. Hold existing retire mutex, same ready predicate/order, unlink and fsync unchanged. Test exact order and allocations across dense/sparse/mixed maps including 4096/8 and 4096/4096, actual original Go/CLDR pack retire lifecycle (old read lease, deferred/retained exact, reopened/deep), local real first-unlink error prefix and retry. Normal/race/identity/replay. This is allocation traffic, not a claimed end-to-end disk throughput gain.


Exact original historical artifact sha256: 4bf900d9de98a75e15ceb8f774a1f11f504248274a17580e36d9bfa9f094914c. Independent study or checkpoint; not a cumulative patch.
