Test-only Go 1.27 JSON v2 stream using v1 options passed exact 4096/16384/32768-row native original payload identity and invalid/nil controls. 32768 row native median 16.585ms and 10.35MB allocated, v2 streaming median23.248ms and 672–9272 bytes; v1 Marshal median51.367ms and 61MB. v2 streams exact payload but does not directly solve framed digest length/CRC; no extra minimum Go requirement or production adoption. Preserve as a low-memory alternative for future measured streaming export.


Exact original historical artifact sha256: 191efc93a7bab0ee9fec8a40dee32fba8064b155dd81307814a4a0a332675400. Independent study or checkpoint; not a cumulative patch.
