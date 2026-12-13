# MA2606: compare actual proof cache charges with the DF88 admission estimate

DF88 prices decoded frames against the root's size but retains a
separate frame cache in every opened in-memory delta body.
Measure what the actual readers retain after verifying naturally
migrated ordinary and fragment-edited histories and compare the
engine's own byte accounting to its admission weight. Report
retained frame accounting, not RSS, allocation or peak proof
traffic. Real cache observations constrain any follow-up; no
policy or stored format change in this measurement.

All 12 natively migrated bodies across the three fixtures verified
exactly. In the dense edits-every-96-bytes case, the admitted charge
was 4,456,448 B on each delta. The engine's own tracked retained
components were 5,890,834 to 12,681,164 B; the worst held two delta
bodies including 10,364,271 B of decoded-operation accounting.
The normal and sparse controls instead overestimated the known
end-of-proof retention. The estimate is not a hard limit in
either direction, nor is this a heap profile. Test context-wide
retained-program accounting without lowering ordinary service caps.
