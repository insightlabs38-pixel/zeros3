# MA2408: filter multipart uploads by the existing compound cursor before sorting

The upload list collects and sorts all bucket/prefix matches and only then drops tuples before the cursor. Move the exact same (key, upload ID) exclusion before collection. Preserve empty-key marker normalization and bucket validation before any zero-page shortcut. The original delimiter/common-prefix loop remains unchanged for the retained tuples, including advancing the cursor past suppressed members. Compare cursor filtering alone, filtering plus type-specialized sort, and stock. Test exact synthetic result pages for marker and prefix combinations; run genuine signed matrix/same-key/common-prefix/multichar/restart controls. Measure flat first/late, narrow prefix, grouped late, and zero with a large upload roster. Separate from the parts-list study and the active sync/verify branches.


## Result

The exact cursor/prefix/delimiter matrix and ten signed matrix, same-key, common-prefix, multicharacter and restart controls passed. At 65,536 roster entries, early filtering plus typed sort reduced flat-late allocation 2.79 MB→90.4 KB and wall time 31.7→3.55 ms. In the grouped-late lane it reduced 2.78 MB→425 KB and 34.3→6.59 ms. The narrow-prefix late control used 5.49 KB versus 49.3 KB. First-page samples were effectively unchanged; it still has to sort the whole matching set today. A zero internal cap avoids collecting and sorting after checking bucket existence.

These are isolated Store-level medians across five samples, not signed HTTP or concurrent request timings. No new index or limit is introduced. Qualify the filtered typed sort as MA2411 without changing the existing CommonPrefixes loop, version publication, or S3 compatibility scope.
