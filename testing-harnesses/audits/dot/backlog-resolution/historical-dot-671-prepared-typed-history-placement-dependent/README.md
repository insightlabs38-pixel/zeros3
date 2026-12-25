# Unit 671 — typed history archive block isolation
Separate successor delta, **explicitly dependent on accepted #154 unit 668v2** (exact parent Git blob f19f0948f8869e910eaf61e02fb9d8703dbfeafa). Not cumulative backlog integration. Only ordinary native archive writer placement. Mark typed index manifests during root planning, mark their chunks during canonical first-pass enumeration, cut blocks at transitions while preserving record order and existing native verification. No extra reads, no format flag, no proof omission. Ordinary and base-chain controls. Unit 670 paired reference showed 57.76% fewer physical bytes on authenticated index queries. This patch is pending actual typed-carrier qualification; performance evidence from 670 not automatically claimed for the final engine.


Exact original historical artifact sha256: 0a436e244ec444f3869bbd956b237b2df7a7929e6b56b5dfeb10ea7194c145a4. Independent study or checkpoint; not a cumulative patch.
