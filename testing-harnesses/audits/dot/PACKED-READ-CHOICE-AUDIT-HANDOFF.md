# Native packed-read candidate selection

Read-only owner engine `fdb3c553890488ad1c9da2f38c94a96513e60944`.
Audit artifacts only on `audit/dot`; no format or checksum change.

- [MA2783](ma2783/README.md) yields hot copies before examining
  all lower tiers. Actual packed-read CPU fell 14–27% with
  30–100% hits; miss controls were about 5–6% higher.
  Exact order checks, ordinary payload reads and both
  large and source-derived archive cohorts passed.
- Existing windowed serving reads only use the first hot
  location. Test direct primary selection independently,
  with signed exact reads plus live and retired tier controls.
- Production selection remains pending exact-owner qualification.
