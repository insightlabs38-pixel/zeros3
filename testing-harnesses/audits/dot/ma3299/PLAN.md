# MA3299: Do not capture empty multipart maps in online mark epochs

Both consumers of maintEpoch.uploads only iterate immutable captured
parts. A session with no parts at T0 has no root and needs no clone.
Do not filter the live session list, stats, LIST, journal replay or
expiry policy. A session receiving its first part after T0 must enter
the mark through the reconciled journal; a pre-T0 part still protects
its bytes even when aborted after capture.

Check exact signed first-part and abort cuts, observed part roots,
the two digests, restart and current session bytes. Price only native
epoch capture across 32,768 empty, sparse and dense session maps;
report it apart from writer latency. Keep the existing dense reserve
until measurements show otherwise. No persistence-format changes.
