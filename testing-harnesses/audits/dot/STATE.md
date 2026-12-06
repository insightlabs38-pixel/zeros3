# ZeroS3 Dot research state

- MA110 CLOSED: EFFECTIVE allocation-only body-token slabs. Prefer arena-only source; mask/descriptor/stack/handler controls remain experimental.
- Measured closed DF41 0b19341d42fc7d41d35b5f1b88e9794040a7d427 plus existing audit stack through MA108. DF42 8dc73d466158b87c3eefcea7778a3328889070b3 last observed active qualification.
- Source and reproducibility under MA110. Full-operation speed not established; all new layouts preserve existing wire.
- Next MA111 from repCLcompactTableSlots in the audited source, prioritize row-order slot placement and ordering/merge costs before LR64.

- Preferred arena source SHA-256: 15e526b5216b7c3bd485d56f667b7b345929ce230bbc21c5c847936beb088aab.
