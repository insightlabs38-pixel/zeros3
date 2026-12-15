# MA3338: Price the shape of DF103's eligible prefetch index

DF103 already binary-searches its sorted prefetchable-frame list.
An all-eligible interval could be stored as two integers rather
than one per frame, but sparse/no-hit envelopes should keep
today's behavior. Do not implement a production representation
before checking how often long intervals actually occur.

Measure interval count and retained index capacity for distinct
native writer fixtures and migrated archive bodies. Verify
decoded bytes and exact selected frame order under range and
modeled cache cutoffs. Run an exhaustive small-domain model
for the prospective contiguous encoding. The model and geometry
are selection evidence, not a native throughput or RSS claim.
