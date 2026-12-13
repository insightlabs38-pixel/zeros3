# MA2619: defer speculative exports of earlier in-flight aliases

MA2613 found identical imported data and reported plan stats
but 17,004 vs 33,204 actual source bytes. Read preconditions and
chunk availability concurrently as before. Admit optional
exports after preceding source descriptors are known. Only an
independent matching source body with an unresolved predecessor
defers its export to its own ordered finish, where existing
renegotiation reprices it. Do not reuse signed requests or
closures across keys. Preserve exact destination bytes, history,
order, ordinary fallback and earlier-writer conflict behavior.
The extra stage must justify itself on measured source wire
and must not unnecessarily slow unrelated cohorts.

Four focused and four race groups passed. Width four matched
width one's three source exports and 17,004 successful bytes
in every seeded round (stock width four was six and 33,204).
The fresh-destination control also sent three export requests,
and all reported stats and committed bytes/history matched.
Two seeded width-four timings climbed to 95–111 ms, so the
strict gate is not selected. MA2620 tests unrelated slow-head
overlap; the execution timing and traffic savings are separate.
This patch is additive to the optional MA2604 stage-cap code.
