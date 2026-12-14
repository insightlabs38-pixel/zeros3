# MA3064 · Qualify the exact dictionary-index simplification

MA3059 reproduced exact dictionary/frames in a new whole-frame
holdout. Repeated inputs used 47% less CPU in the paired medians;
mixed was 9% lower, with noisier controls. Gram-free frames avoided
about 2 MiB per encode. Qualify the combination without toggles,
independent of MA3057. Compare native positive/negative gram choices
against the exact stock builder and run dictionary/residual lifecycle
and fail-closed checks before releasing the patch.
