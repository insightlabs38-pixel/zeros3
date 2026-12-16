# MA4448: controlled-link latency vs request/byte trade
Repeat the exact signed MA4442 trace shapes, physical geometry and cache
budgets. Insert deterministic fake link delay and shared response-body
rate for remote GETs only, after offload. Compare fixed zero-extra vs
4 MiB read-ahead at two synthetic operating points and two opposing
orders. Exact payload checks and process aggregate time; no public
network estimate, no p95, and no policy promotion.
