# MA2643: make directory fallback visible and let callers require native sync

The directory path suppresses each file's fallback output
and does not currently aggregate it in the CLI summary.
Qualify a count for successful plain PUTs on all-fallback,
mixed and native-only signed runs. This reporting change
does not change whether fallback occurs.

Separately stage an opt-in `-require-native` flag, tested
through the real CLI subprocess, for callers who do not
want an ordinary PUT if native discovery fails. Normal
compatible fallback remains the default; the option requires
a compatible native delta protocol, not a particular optional
publication-generation capability on old ZeroS3 peers.
The report-only patch can be generated independently.

Do not equate an ordinary conditional PUT with the stronger
native generation guard. [Amazon S3 documents If-Match
against the current ETag](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html),
which alone does not distinguish the same-content metadata
or restore cases in MA2624/MA2637. A generic endpoint may
also have different conditional-write support. The option
here declines ordinary transport rather than claiming
S3 compatibility provides the same guarantees.

Stock showed no directory warning with all or mixed
fallbacks. The candidate reported exactly 2 or 1, and
none for the native-only control. The CLI subprocess
accepted healthy directory and point syncs and exited 1
on both controlled strict refusals. The two refusal cases
sent zero ordinary PUTs and preserved the original bytes.
Three focused and three race checks passed; the report-only
patch also passed an independent focused build. The first
race attempt found a callback assignment in the fixture,
not the product; its setter now uses the helper's mutex.

On stock DF88, apply directory-fallback-reporting.patch
alone or follow it with require-native-addon.patch.
