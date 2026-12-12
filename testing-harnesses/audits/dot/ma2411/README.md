# MA2411: qualify exact cursor filtering for multipart upload lists

Forward-filter already-excluded tuples under the same Store.mu snapshot before a typed sort. Leave the existing outgoing cursor, prefix suppression, grouped-member accounting, empty output, XML, publication and bucket validation unchanged. This separate patch does not implement a bounded heap or hold the lock during sorting. MA2408 found roughly unchanged initial-page time and major reductions in late-page memory/work. Compare the untouched old procedure across the synthetic marker matrix plus actual signed same-key/group/resume cases and the existing large traversal test. Both Linux builds and targeted races are required.

This preserves the baseline's general-purpose [S3 compound marker and CommonPrefixes rules](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListMultipartUploads.html), not new S3 Directory Bucket behavior. Performance conclusions remain method-level until concurrency is measured. Pending.
