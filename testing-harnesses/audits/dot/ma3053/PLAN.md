# MA3053 · Reservation on proven multi-frame output

MA3047's wide raw arm was one large literal frame and had little to
reserve. Isolate the existing exact writer reservation on 16+/64+
actual frames using explicit program budgets. Real compressed and
decompressed releases cover high and low payload ratios. Require
framing and serialized bytes identical, at least 10% lower alloc in
the high-payload pair, and no repeatable >5% slowdowns beyond A/A.
Do not re-enable MA3047's losing compiler cutoff.
