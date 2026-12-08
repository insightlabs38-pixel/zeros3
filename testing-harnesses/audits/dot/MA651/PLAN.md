# MA651: do not schedule chunk checks already proved by DF55

Official DF55 independently streams whole remote packs. The subsequent chunk pass still allocates and physical-sorts an order for all referenced digests, then skips those already proved by a passed remote stream. This overhead is separate from the unavoidable read/verification and from the cache seed. Preserve the existing remote verification, exceptions, retired checks, fallback reads and final failure order. Schedule only unproved digest IDs, with the same physical order, or no chunk worker when all are proved.

Two gates: (1) actual native all-remote and mixed local/remote stores, validate remote and local bytes and exact report digests, count actual schedule and independent GETs; (2) investigate whether the cost is large enough on higher digest fan-out, and require no broad regressions before preserving a selected patch. No changes to proof traversal, signed requests or cache admission.
