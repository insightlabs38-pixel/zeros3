# MA2297: interaction check for three already-qualified changes
Enable lazy independent DEFLATE, exact ordinal context sampling and earlier release of redundant prepared input together. Use MA2292's actual offline repack path, A/B/A order, fixtures and verification. All 54 repacks had identical lists of whole-file pack SHA hashes, codecs and sizes, plus 3,276 exact reopened-object reads.

| Store | Allocated bytes vs two stock controls | Process CPU | Wall |
|---|---:|---:|---:|
| 1,280 small JSON objects | .884 / .883 | .887 / .899 | .882 / .912 |
| JSON + nginx release windows | .993 / .992 | .953 / .990 | .946 / .986 |
| JSON + curl release windows | .990 / .978 | 1.026 / .997 | 1.019 / 1.000 |

The pure small workload kept the lazy-writer gain and reduced allocation ~12% total (not three gains added together). Mixed stores allocated modestly less, with no timing improvement consistent across both. The retained-heap finding remains specific to the MA2289 checkpoint. This is instrumentation, not the clean aggregate patch. Reproduce by running MA2283, MA2288 and MA2289 first, then bash ma2297/run.sh from the audit harness root.
