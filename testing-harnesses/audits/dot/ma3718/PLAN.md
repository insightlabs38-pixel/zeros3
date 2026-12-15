# MA3718: avoid scheduling/copying already-validated ZIP raw metadata

The current parallel ZIP path queues one goroutine and bytes.Buffer per
segment, including raw archive spans already owned by the parsed immutable
table. Separate physical replay work from output ordering: establish raw
slices before launching workers, preserve output position and write order,
and keep trace accounting, limit charging and all reconstructed-entry work
as before. Compare stock, raw alias retaining the scheduler, and raw alias
bypassing the scheduler. Do not expose the rep table or alter serialized
bytes; io.Writer may not retain or modify the supplied data.

Price authentic Pydantic wheel and SQLGlot wheel and separately a small
metadata-dense archive plus a one-entry serial control. Count actual
parallel raw routes, match complete/range outputs and an injected ordered
writer refusal. Source parity is necessary, not a signed/network or cold
storage result. If savings are allocation-only or weak, retain as
experiment until a clean independent signed qualification.
