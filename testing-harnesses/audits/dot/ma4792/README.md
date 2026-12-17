# MA4792: archived digest stays binary on compact live DELETE

Current owner f6020da0439d4ae0cfb017bd66b943afba88cefd,
experimental mechanism independent of MA4786 and MA4790.
Exact 397 same-input encoding cases checked the compact bytes
and separately legacy JSON, including invalid compact archive
shapes; both lanes passed. All 72 rotated live ext4 fixtures
passed signed XML, positive journal growth, retained history
and deep reopen. The initial admission-floor refusal produced
no timed samples; capacity was restored and the missing lanes ran.

512 live keys: ordinary 11,458→9,922 allocations and
1.714–1.742→1.640 MB allocated; race 11,985–11,987→10,452
and 1.779→1.734 MB. Fewer allocation calls than both controls
in all six rounds at both sizes and both lanes. The candidate
beat both latency controls in only 1/6 ordinary and 2/6 race
at 512 keys; no live latency claim. Retain as an experimental
allocation option, not a clean production stamp or a promoted
default. Do not broaden to the overwrite/restore paths.
