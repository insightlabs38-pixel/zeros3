# Ideas beyond DF207

- A two-phase rollback across servers needs a decision record that both follow (Chardonnay keeps such decisions apart from the data they concern). Captures and commitments would be its participants' names; intents (section 16zx) its prepared states.
- `restore_prefix` into a bucket with S3 versions: rows of a transaction would have to carry the version IDs and markers that S3 clients see.
- Labels on captures that a retention rule by age or count understands (keep one a day for a month), instead of a series per kept state.
- A comparison could stream to a client that applies it: `diff` with content is the difference that `checkpoint restore -update` computes at the client today.
