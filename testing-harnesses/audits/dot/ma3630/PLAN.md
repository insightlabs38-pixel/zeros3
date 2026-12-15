# Measure real checkpointed prune plans with late materialization
Build from MA3624 only after its binary projection validates.
Traverse the existing pinned merged history view in key order
and project disk rows directly into the final plan. Overlay
rows still use the current immutable typed selection; single
key lookup remains unchanged. Preserve whole row structural
checks, archive counts and sequence fallback, and never return
a partial result on error. Price real ext4 namespaces with
checkpointed + newly overlaid histories, mainly protected,
dense keep-last and no-match cutoff. Adapt only on evidence.
