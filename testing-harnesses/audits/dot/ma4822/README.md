# MA4822: clean guarded compact restore inventory

Pristine DF123/124 owner f6020da0439d4ae0cfb017bd66b943afba88cefd;
standalone final stamp 4c2a2c8c28999edbd7cd4e4fdb205510abffb830. Only full restore
inventory at or above a 64 KiB response gets compact decoding.
The stock buffered transport, late read and typed-error fallback
on the same body, and source witness/order are preserved. Public
show/list behavior is unchanged.

Nine ordinary and nine race groups, three focused retire-all,
Linux amd64 and arm64, exact forward and inverse. Wide native
signed restore landed all 512 entries, explicitly sent native
namespace batches and no individual commits, with exact sampled
signed bodies; 8 entries stayed on the stock inventory. A wide
bad final row produced exactly the old error and no destination
requests. Legacy/paged, same/cross-store, replay and witnesses
passed. The ARM cross artifact was written to regular alternate
storage and SHA-verified.

MA4816's real signed 24k inventory after-GC heap result is
retention only, not a whole restore time, peak RSS, or server-only
effect. This is a standalone audit candidate, not a merge.
