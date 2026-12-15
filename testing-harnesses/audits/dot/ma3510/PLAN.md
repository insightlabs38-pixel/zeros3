# Price empty bucket deletion against unrelated active multipart work
DeleteBucket currently scans every in-flight multipart upload under
both journal commit and namespace locks even when only other buckets
have uploads. Audit whether measurable: 0/256/4,096/65,536 isolated
foreign rows, actual signed DeleteBucket, and instrument only the
locked scan and full signed request. Treat injected wide metadata as
a scale control, not production recovery evidence.

A separate real durable fixture tests correct denial with a local
upload, same result after reopen, success after local abort, persisted
absence on another reopen and an untouched foreign upload. Audit all
authoritative create/finish/abort/replay/checkpoint hydration sites
before even proposing derived counts. No filtering, skip, cached
counter or runtime policy change in this first trial.
