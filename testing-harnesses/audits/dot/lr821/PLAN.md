# LR821 · Bounded deferral for tiny-stale record-only authority groups

LR818's absolute record-only floor reduced modeled copying on hot
traces but left some space/tombs after idle calls. Holding tiny
regions forever is not required. Compare the qualified spotless
baseline with a 32 KiB floor that admits previously tiny groups
after two or four maintenance opportunities since first eligibility.
Fully live groups stay ineligible and tomb-bearing groups retain
their existing rules. Treat time as maintenance calls, not wall
clock, and count admissions by the deadline explicitly.

Use two new seeds per spread/stable/rotating trace and six no-write
calls after activity. Measure copied frames, retained blocks, tomb
debt and independent exact replay. MINOS's invalidation slots use
write volume, not this notion of time; they motivate measurement,
not a claim of algorithm equivalence. No new native default.
