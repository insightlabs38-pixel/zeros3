# MA3372: single-pass selective reconstruction of age-pruned rows

MA3367–MA3370 show that validating a namespace row then
re-decoding it on any expiration can waste work. Test an
independent approach: parse each archived entry once, decide
eligibility from row ordinal and archive time, validate all
fields, and materialize only entries the plan can retire.

Keep-last protects the tail only when persisted sequence
order is strictly increasing; fall back on zero deltas or
wraparound where sorted semantics could differ. A malformed
row goes through the incumbent decoder for exact errors.
Preserve all bytes/encodings, validation of skipped values,
cutoff ties, selected ordering and plan totals. Overlay,
single-key and non-age planning remain on existing paths.

Compare all-young, all/partially old, earliest/latest, and
chronologically disordered native published pages under
ordinary and race. Price allocated bytes and elapsed on the
same data as the prior experiments. No production change
before interoperability and ordinary-path controls.
