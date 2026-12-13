# Isolate the compact locator's mixed-batch CPU cost

The prior clean compact layout saves opening allocation and roughly
20% retained bytes but failed large mixed-batch CPU. Keep the same
validated layouts and fingerprint checks. Hoist the layout choice
out of the per-digest loop, retaining the original two-phase lookup;
compare a fused pass that trades locality for less intermediate work.

Use the MA2777 large and authentic archive stores and exact seeds.
Keep owner/placebo and the untouched compact executable, plus
original, hoisted and fused modes in one new executable. Twelve
balanced rounds across all three hit mixes with exact outputs,
row counts and 512 actual payloads per trial. Instrumented original
helps isolate code-layout effects. Prefer only an alternative that
reduces large mixed batch CPU ≥4% vs instrumented original, no
preregistered CPU/wall gate miss to exact owner across normal
controls, ≥18% retained savings, and no change to files. Otherwise
keep the incumbent and the measured artifacts.
