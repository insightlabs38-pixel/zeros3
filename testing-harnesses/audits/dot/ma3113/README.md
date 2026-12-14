# MA3113 · Narrow ordered history-prune planning on DF94-close

The experiment compares two separate changes: reuse a read-only
selection prefix where safe, and consume the ordered namespace view
rather than collect and sort a duplicate key map. No deletion was
applied. All six native case families produce exactly the same report
and selected IDs, including missing keys and no-op/timestamp controls.

There are 4,096 exact ordered/non-monotone selection cases and 1,200
exact native plans per phase. The combined arm used 3.9–5.3% fewer
allocation bytes on the three whole-bucket lanes and 8.3% fewer on
the selected-prefix lane. Timing controls matter: the drop-all A/A
shift was 0.87×, close to the candidate's 0.82×. Fully protected
no-op planning was more promising (0.69× candidate vs 0.96× A/A).
This screen does not claim a broad CPU or apply improvement.

MA3119 separately checks fully protected persisted rows in a
consolidated mixed-depth test namespace. Keep the current prune policy; prototype code is
pinned to DF94, not qualified on the current owner.
