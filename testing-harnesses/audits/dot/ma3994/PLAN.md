# MA3994: avoid unused hex digests in projection journal replay
The whole suffix still decodes each record and validates every
existing field and frame. Projection consumes only changed
bucket/key; use the engine's existing typed binary decoder so
archived digest hex and parent object materialization are not
performed solely for this consumer. No skip-by-prefix, no parser
duplication, no change to text journals. Measure real overwrite
and delete-heavy J2 vs uncompressed legacy controls, exact sorted
scopes (all, prefix, absent), signed namespace projection and
ordinary/race. Test new read-only DF110/111 owner only.
