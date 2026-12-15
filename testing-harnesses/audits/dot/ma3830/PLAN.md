# MA3830: after oversized prefetch, leave its bytes alone
MA3802 showed that clipping an oversized speculative prefix can waste
64x wire on a head-only control. Instead skip it without fetching a
single prefix byte; optionally admit later *whole* tiny spans. Compare
old return, skip and continue, and separately a two-page suffix limit.
An irrelevant late-tail prediction is a required negative control;
also keep prewarmed and ordinary rows. Same existing hard global budget,
cache page alignment, fill/close lifecycle and verification. Do not
claim signed caller performance or choose a default merely because
foreground misses move to prefetch.
