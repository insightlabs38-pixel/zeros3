# MA1240: find the live manifest projection crossover

MA1239 assesses actual offload plans. Separately fix the locator shape
and vary how many digests the metadata path looks up. Compare full
binary usage walk, direct primary lookup, and existing batch lookup
using bounded scratch. Use native in-memory indexes versus the same
verified packs through persisted locator runs. Include missing file-
backed manifests and duplicate stored locations. This fixture labels
known digests as manifest metadata for algorithm attribution only;
do not treat it as a real root mix or change offload defaults.
