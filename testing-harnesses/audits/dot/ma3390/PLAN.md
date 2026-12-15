# MA3390: avoid discarded hex output in bulk descriptor framing

Binary bulk requests consume only the decoded digest bytes. The
canonicalizing helper always produces a 64-character string, and the
request writer discards it. Preserve one shared validation policy and
keep all other callers unchanged. Pass mixed-case, bad-width/length and
exact wire cases, signed sync/fetch/restore and race/build checks.
Price the exact stock encode loop independently at 1/128/4,096
descriptors; no claim for whole-transfer latency.
