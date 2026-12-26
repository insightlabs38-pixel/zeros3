ACCEPTED independent native #376. Exact DF207 input367e0d4cf7129644c1a54e30b5a637db4be4da66, finalec554307ef2d5bb98178b5a57215b600e619d2de SHA256 fd4c75a483cd2301a2ca900c9885f390da1b29d5f709b42a0adf8ba8a3057a76. Normal, race, producer and exact replay PASS. All four actual native hash profiles and 256/8192 leaves, actual shared DAG with genuine source-derived payloads, native published representation and full exact physical closure ordering, reconstructed whole original archive byte-for-byte, native source/reopen/deep. Remove per-visited-node physical SHA map; only synchronous last verified SHA is needed by immediate Expand callback and Decode never consumes a history. Existing full native hash and section validation preserved, no format. Normal8192-leaf median two rotated pairs:
|native hash tag|Decode old/new ms|Decode alloc MB|Expand old/new ms|Expand alloc MB|
|---|---|---|---|---|
|1 SHA3|34.5/33.0|17.77/15.94|43.9/33.0|11.75/9.92|
|2 SHA512/256|33.9/31.1|17.77/15.94|32.6/24.8|11.75/9.92|
|3 SHA256 direct|20.9/19.2|10.81/8.98|17.0/14.7|8.98/7.15|
|4 SHA256/16|30.3/30.8|17.01/15.17|24.8/22.8|10.99/9.16|
1.83–1.84MB lower allocation across wide complete runs (10–20% of total). Tag4 Decode timing near parity/slight regression, explicit; no codec or storage default changes. Actual tested formatted patch SHA 8bc5ceba689517204cf9dabf501ebdbcefebe80b786c35e0209f35ba7f6fdbec.
