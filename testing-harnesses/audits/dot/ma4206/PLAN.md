# MA4206: reconcile live-sibling retention at physical record granularity

MA4192 keeps a real sibling and finds zero native ext4 reclamation
after flatten, unlike MA4166. Its logical-role intersection is zero,
so it does not prove there are no shared physical records. Inspect
both complete representation graphs, expand each virtual component
descriptor into its exact CAS record digests, and count verified
record payload overlap and union before/after the same retirement
rewrite. Keep the existing signed controls, explicit root proof,
reopen, and normal/race. This is physical-record identity accounting
and logical payload sizes of those records, not allocator/device bytes.
Never infer release from names, representation node IDs alone, or
unretired siblings. No default or format changes.
