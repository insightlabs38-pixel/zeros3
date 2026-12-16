# LR1000: tiny-frame grouping does not survive every mixed-cache schedule

Independent global decoded-frame LRU model on LR998's exact three public
Safetensors layouts. Reuse keyed by encoded data and transform width.
486 arms: physical record 16/64 KiB, small-tensor, distributed-prefix and
whole-tensor scopes, three layout families, three request orders, 0–1MiB
decoded budgets, and direct admission versus ideal second-use admission.
Same three request passes in each order. No threads, service time, OS/browser
state, pack cache, or production data. Second-use history is unbounded and its
tracking overhead is not priced; treat it as a counterfactual, not an LRU proposal.

Run `python3 lr1000/model.py ma4168/fixtures.json ma4168/data` after pinned acquire.

At 64KiB physical frames, cold small-tensor prefixes cost 6.22MB encoded
source in the grouped option, 1.57MB in independent tensor frames. A global
16KiB decoded cache drops grouped traffic to 1.61MB when each file is loaded
as one batch, but costs 5.90MB when the same per-file queries are interleaved
one request at a time across all three files. Independent frames stay around
1.56MB in either order. At 64KiB decoded cache each grouped batch recovers
most bandwidth and lowers (modeled) calls (**198 vs 441** object-cycle,
**204 vs 462** interleaved), yet encoded source is still 3–7% higher.
Waiting until second use increases grouped source to 2.04–2.07MB at that
budget: it misses immediately repeated small-frame reuse.

Distributed tensor prefixes still lose with grouping at 64KiB cache
(**682KB vs 198KB**). Whole-tensor object cycles nearly tie (~19.13 vs 19.15MB).
Group tiny tensors only if native controls measure scope and competing
cache hits; the phase order can move the apparent break-even capacity by 4×.
