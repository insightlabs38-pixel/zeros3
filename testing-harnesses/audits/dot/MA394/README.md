# MA394: Index report-only status writes in large optimizer applies

The publisher used to scan every planned report row after every status change. Index large slices by their exact SHA string once and write each matching report index (including any repeated report rows). Keep small reports on the original scan. Overall state updates and actual publication order, decisions, errors and records are untouched. The lookup accepts only the same canonical lowercase SHA strings matched by the old reporting path.

At 16,384 synthetic report rows, the complete status-update loop was 1,157.0→3.75 ms and 2.22→0.87 MB (six interleaved medians), including the new index. Output JSON, duplicate-row behavior, no-op missing updates, and repeated transitions are byte-identical. This is the overhead of status annotation, not a measured whole-optimizer speedup. The native DF24 apply comparison passes when combined.

MA395's isolated source probe shows the report-only change causes no producer identity delta. The selected path follows MA392, then the regenerated table. A separately retained exact status-only patch applies after MA382; prior generated-table drift in that overlay is documented in MA395. Native/race/static outcomes for the selected aggregate are in MA395.
