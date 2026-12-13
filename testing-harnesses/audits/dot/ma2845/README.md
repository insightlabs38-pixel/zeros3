# MA2845: compatible word loads still need applied evidence

Reading the two lengths and the codec/reserved bytes in native words
preserved every checked record. Across 768 scan or scan-plus-locator
passes, ordinal, file identity and real locator results were exact.
The V1/V2 coded fixtures each contained genuinely compressed rows.

The raw scan-plus-locator CPU medians were both 0.863× stock, but
the changed parse phase by itself was about 0.949× in each raw arm
and won only four of six pairs. Compressed V1/V2 controls were near
parity, allocation unchanged. The inconsistency between affected
kernel and total CPU does not yet justify a patch. [MA2847](../ma2847/PLAN.md)
adds a same-binary identical-path placebo to applied native reload.
[Paired summary](raw/summary.json).
