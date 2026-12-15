# F35 state

Status: F35_COMPLETE
Lease: released 2026-12-15T00:39:49Z (owner token f4b23bdb43716779ee606650ce36f317)
Branch: audit/f35-durable-write-economics, directory testing-harnesses/audits/F35 only.
Engine pin: research/next 619728c8156c3cf814211c0eee9e356c83e35194 (DF92_COMPLETE DF93_COMPLETE DF92_DF93_INTEGRATED; fast PASS, authority PASS).
Not pinned: research/next head 0fdbf4758 (DF97_DF98_INTEGRATED) and e2a62797a (DF95_DF96_INTEGRATED): published fast/authority receipts FAIL (1 each, TestDF92LooseInventoryConcurrentPublish load flake). No zeros3.go hunk between 619728c81 and 0fdbf4758 touches a sync call or the PUT/publication path (checked at claim).
Predecessor: F34_COMPLETE 1e6b4f7b3 (lease released 2026-12-14T15:06:11Z).
Result: README.md (verdict: no adoption; C2 confirmed only under a modelled slow flush and failed held-out H2; P1/P2 Pareto), IDEAS.md, patches/, raw/.
Open assigned work: none.
