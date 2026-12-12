# MA1826: qualified raw replacement verification scratch reuse

Standalone pinned DF79 patch `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Includes the exclusive offline local raw FD path from MA1815. In this same scope, a final verification worker may retain and reuse a temporary raw buffer because the caller always discards its returned view. Worker-owned scratch never enters regular staging, serving, compressed reads or shared windows. Still parses the header, hashes the whole raw record, verifies the output, and only then permits retirement.

MA1823's paired 64 KiB-source fixtures measured ~47–48% fewer bytes allocated per complete raw repack. The standalone qualified native lane copied 576 records, wrote 37,787,984 bytes on both sources, and matched every reopening range. Six focused tests, five race checks, exact zero-fuzz apply and Linux amd64/arm64 builds; one source-only producer stamp and unchanged producer sums. No format, durability or configuration changes.

This includes MA1815, but not the independent outside-copy preflight shortcut of MA1824. Use one re-stamped combined patch if applying both independent add-ons.
