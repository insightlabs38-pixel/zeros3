# MA4760 complete: clean bounded remote raw carry candidate

One-stamp patch against the exact DF121/122 engine. Only serial
offline uncompressed replacements whose entire staging batch is
contiguous in one sealed remote source qualify. The old reader
handles multiple locators, loose priority, noncontiguous records,
standalone singleton, and failures. A chosen batch reads at most
128 KiB per request and verifies every record header and SHA-256
before the existing pack writer consumes bytes.

The clean patch wrote the exact stock canonical replacement ID in
four signed tests: clean, header fault, payload fault and immediate
range failure. The clean eight-record source used 49,280 bytes in
one GET; fault cases used the ordinary verified path instead.
Seven groups passed normally and under race, including the
14-cut existing local Repack matrix, four remote offload cuts,
and economic cleaner/proof controls. Two retire-all groups, both
Linux builds and exact forward/reverse artifacts were verified.

[MA4762](../ma4762/PLAN.md) is a distinct hard-process-exit test
whose child actually chose the new path. Do not attribute those
results until its receipts pass. No claim for compressed, online,
warm-page or noncontiguous carry, nor automatic production enablement.
