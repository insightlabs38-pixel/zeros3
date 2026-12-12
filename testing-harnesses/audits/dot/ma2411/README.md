# MA2411: qualify exact cursor filtering for multipart upload lists

Forward-filter already-excluded tuples under the same Store.mu snapshot before a typed sort. Leave the existing outgoing cursor, prefix suppression, grouped-member accounting, empty output, XML, publication and bucket validation unchanged. This separate patch does not implement a bounded heap or hold the lock during sorting. MA2408 found roughly unchanged initial-page time and major reductions in late-page memory/work. Compare the untouched old procedure across the synthetic marker matrix plus actual signed same-key/group/resume cases and the existing large traversal test. Both Linux builds and targeted races are required.

This preserves the baseline's general-purpose [S3 compound marker and CommonPrefixes rules](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListMultipartUploads.html), not new S3 Directory Bucket behavior. Performance conclusions remain method-level until concurrency is measured.


## Result

Producer-stamped engine a245bfd06a84d373b82770f6aa315db6003faa15 on integrated DF84/85. Exact patch reapplication, ten focused checks, four race checks, and CGO-free Linux amd64/arm64 builds passed. The stock comparison kept every key, upload ID, continuation marker and delimiter group identical. Genuine signed Unicode, multicharacter delimiters, compound markers, restart, and the 1,200-upload traversal passed. Early bucket and zero-page behavior was preserved. No sort is done while holding the lock.

MA2408's original isolated performance measurements are kept as scoped evidence; MA2414 measures the exact qualified code together with the part-list patch. MA2415 separately tests waiting time rather than inferring foreground latency from total sort durations.
