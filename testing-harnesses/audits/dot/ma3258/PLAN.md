# MA3258: Native signed holdout for the two cache-policy signals

After the independent mechanism tests, exercise stock, feedback-only,
recency-only, both and a repeated stock control through actual signed
GETs and the actual optimizer materializer. Choose a one-shard corpus
of ordinary verified 4 KiB objects to keep comparisons legible.
Replay stable overlap, a foreground-set shift, and a streaming sweep.
Every response is exact; count cache misses separately by caller and
admissions. Disable age expiry only in this replay to isolate policy
(the expiry contract is separately proved). No elapsed-time or
production-default claim from a sequential interleaving.
