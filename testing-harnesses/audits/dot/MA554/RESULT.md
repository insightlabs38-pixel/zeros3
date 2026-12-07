# MA554: retain proof heap gains without refactoring LIST's decoder

**Candidate passes isolated parity and held-control gate; composition pending.** Exact eebef57c832d11a1a9192783f70659d916436d7ce713ac2ecd1ae857817f6608 above MA541. Only proof-only code differs. Direct row key/framing parity passed 16,384 known valid and 16,384 deliberately short record prefixes; existing generation damage, malformed interior, count/hash and namespace lifecycle tests passed unchanged.

Both pinned panels used the exact sealed physical images from MA551 and the same previous baseline binary. Full proof allocation stays 289,248→145,264 B (curl) and 78,336→60,784 B (nginx). Full CPU 0.81–0.91× corresponding aliases on curl, 0.78–1.03× on nginx. The four curl LIST controls were 1.07, 0.97, 1.05 and 0.92× respective aliases: no persistent sign, with materializing function source unchanged. nginx LIST had one 1.16× outlier; other three 0.88–1.01×; nginx validation also had one 1.19×. Serving throughput is not claimed. Keep original validation, mutation detection, LIST order, disk format and independent proof; advance only to exact combined QA.

[Pin 0](frozen-0.tsv), [pin 1](frozen-1.tsv), [raw](receipts.log.gz.b64) (base64 then gzip). MA555 requalifies on selected MA549.
