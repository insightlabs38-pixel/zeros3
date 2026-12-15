# MA3368: qualify protected exact-key planning

Share the incumbent overlay/frozen/table point lookup and
leave ordinary history decoding intact. Only the prune
point helper can use the existing checked protected-count
proof, under the same point lock, with the old decode/error
fallback for an eligible row or uncertain evidence. No iterator
or format change.

Confirm real published history, existing point readback and
current bytes, exact protected count, eligible selection,
overlay/tombstone/absent precedence, checkpoint/snapshot tests,
race, both Linux builds and exact inverse. The native MA3365
price is the laboratory ablation, not the clean stage's new
general history-path timing.
