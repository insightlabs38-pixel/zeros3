# MA3268: Standalone compact multipart mark on DF97/98

Apply the [forward patch](sealed-df9798-compact-multipart-run.patch)
to engine blob `aa73397937384e88f2646b2417ef8ce3327ffb0d` at
`0fdbf4758`. Result blob `95a8d0d4c9aaf38561062a3dd7a92775aad3eff1`.
The [inverse](reverse-df9798-compact-multipart-run.patch) restores
the exact owner bytes. This is separate from the hedge patch and
does not share its producer stamp.

A run of multipart live roots sits between the same other root
categories as before, with no duplicate pointer roster and one
step instead of a manifest-shaped row per session. Part-number
order, validation, observer contents, accounting and empty
session visibility are unchanged. No storage format, retention,
HTTP or serving-cache policy changed.

The clean fixture observes the exact ordered current object,
three live multipart parts, snapshot and retained history.
An empty upload still appears in its list. An independent real
loose-expiry/reopen test preserves shared data; the complete
focused DF97/98 matrix and producer check also run.

[MA3262](../ma3262/README.md) supplies the differential allocation
evidence: 70.96→21.66 MB on its 65,536-session mixed scan with
stock part decoding held fixed. The clean patch does not claim
that reduction for a whole maintenance command or process RSS.

All 15 focused groups passed normally and under race. Both Linux
amd64/arm64 builds, the producer stamp, patch reapplication and
inverse passed. This is an audit artifact, not a production branch change.
