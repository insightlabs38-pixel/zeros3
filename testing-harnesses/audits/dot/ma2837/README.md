# MA2837: fewer allocated blocks, but warm direct probes lost

Two complete synced lab files reused the validated payload/body prefix
and replaced only the index with exact 40-byte raw rows and a lab
marker/footer. These are deliberately not valid ZeroS3 packs. A new
stock control was written with the same procedure. All 196,608
sampled index and payload digest checks agreed with the originals.

| Pack fixture | Stock allocated | Raw40 allocated | Warm direct CPU |
|---|---:|---:|---:|
| 4,096 archive-derived records | 544,768 B | 495,616 B (−9.0%) | 1.214× |
| 53,567 native small-object records | 11,329,536 B | 10,686,464 B (−5.7%) | 1.155× |

The cached-buffer result did not carry into this direct-file test:
all 12 candidate pairs used more CPU and wall time was also worse in
11 of 12. Both arms read the row and then the payload independently.
This is not the production GET path. Hold a format change and
[separate the cost of metadata windows](../ma2838/PLAN.md) before
retaining a storage prototype. [Paired evidence](raw/summary.json).
