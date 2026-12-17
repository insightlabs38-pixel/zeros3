# MA4556: verify the cache working-set cliff natively
Use real pack-derived metadata and distinct stub keys, replay 199/225/
242/249-key cycles. Compare stock, instrumented charge-only policy, and
the clean compact patch. Check exact parsed entry payloads, first and
third-pass admissions and real retained buffer bytes. This isolates the
cache's local metadata work rather than remote byte traffic.
