# MA4702: actual survivor collection after live tiny-pack coalescing

Take the live-root plan from MA4692 through deletion of 31 of 32
distinct roots, explicit history prune, offline local GC, and signed
remote collection. Reconcile the original signed remote object bytes
against actual deletion plus signed listing afterward, and require
the one retained body and every deliberately shared-root control to
remain exact. No new retention rule; collection runs only against
the in-process managed fixture. Compare both fan-ins and direct
offload with unchanged code.
