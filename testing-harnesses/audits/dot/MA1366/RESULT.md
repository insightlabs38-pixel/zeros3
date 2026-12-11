# MA1366: qualified bounded scratch for verified raw manifest time reads

Independent patch on integrated DF71/72, separate from adaptive
descriptor-order selection. For large mostly raw hot pages with
small manifest records, LIST reuses one 4 KiB buffer through the
engine's existing header/digest verification. The decoder consumes
only checked scalar time before reuse. The original path remains
for other forms, lookup failures and small pages. The optimization
does not change a manifest, pack codec, or XML response field.

MA1365's local signed raw page used 1.175 → 0.858 MB and
2.42 → 1.83 ms; the compressed, mixed, loose and short cases
skipped the path. These are local fixture measurements.

The clean patch passed twelve focused groups normally and under
race, including signed legacy ZMF2 and ZMF4, compressed and loose
fallback, pagination/encoding, and byte-identical signed LISTs
during real pack retirement. Both Linux architectures built.
The producer keys stayed unchanged and zero-fuzz reconstruction
matched the exact tested source. No protected branches were changed.
