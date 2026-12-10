# LR409: replace the initial capacity estimate

The initial native functional checks passed, but summing every slice capacity independently counted the same raw backing recipe once for each page-header view, inflating wide estimates to roughly 289 MB. Do not use that capacity result. [LR410](../LR410/RESULT.md) merges shared backing regions, checks an explicit alias fixture and compares the charge against independently retained live heap before interpreting timing or admission. Source here is retained only to reproduce the rejected estimator.
