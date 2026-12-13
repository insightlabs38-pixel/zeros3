# MA2654: carry the exact local commit-body prefix back to the planner

With source roster sharing, a large source response can
fit while its ordinary outgoing commit request still
exceeds the cap. On that local, pre-dispatch error only,
return an exact fitting prefix from the rendered control.
Reuse the existing bounds-checked window-size advice
without compressing commit bytes or touching retry rules
after an ambiguous write.

Independently render the predicted prefix and the next
row to prove the real 16 MiB boundary. Then replan with the
advice and require no actual writes during either step.
Apply only on the MA2652 lab base; this is an encoding
and batch-size experiment.

In the real 200-source plan, 183 entries rendered to
16,697,309 bytes; 184 took 16,788,551 bytes and did not
fit. The signed replan accepted exactly 183, not 100,
and sent no commit or point writes. Both selected
focused and race groups passed, including the existing
overlapped-window control.
