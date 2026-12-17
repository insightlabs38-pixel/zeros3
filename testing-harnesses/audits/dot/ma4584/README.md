# MA4584: equal-worker manifest batch holdout

Four workers in both modes, alternating stock/batch order, a genuine
signed file-backed peer and artificial 1 ms loopback request delay.
All 384 results were exact in each round. Low absence used 16 batch
plus fallback requests instead of 384, with four fallbacks including
the large row. The every-fifth-missing arm used 89 requests with 77
fallbacks. Timing in the two ordinary pairs:
- Low absence: 144–154 ms point, 38–40 ms batch.
- Higher absence: 140–142 ms point, 51–68 ms batch.

Race checks agreed on counts, digests, decoded UUID and missing
outcomes. Timing is only the measured paced local fixture; no claim
about WAN sessions, overload, production repair wall, or authority
qualification. The demonstration route is not registered in the
engine. A practical next gate is bounded server-side body admission
before oversized rows are read, plus validated staging and version
negotiation.
