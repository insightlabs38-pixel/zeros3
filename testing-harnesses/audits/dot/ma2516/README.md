# MA2516: destination-only conditional identity on signed directory sync

Only this destination path needs an ETag, not the full ordered data manifest.
The additive field is omitted everywhere else; existing v3 peers ignore
unknown JSON members and return a full descriptor, which still takes the
original validator. Current-only projected replies have an explicit type
marker and exact protocol, bucket and key checks. Both server modes use the
same verified served-manifest lookup. The projected mode checks the same
chunk-length and total constraints without allocating text digests; unusual
cases use the full path. Source descriptors, retained version describes,
commit preconditions, authentication and chunk transfer keep their existing
paths. Test native signed requests over whole release archives, plus empty,
absent and invalid cases. This is a compatibility proposal, not a rollout.

Result: the actual signed describe response shrank from 26,206 to 989
bytes for two whole release objects, one empty object and three normal
error results. ETags, immutable revision IDs, error bodies and statuses
matched. A real directory rerun published the versions without uploading
payload, and correct escaped signed GETs verified restored bytes. Four
focused groups and two race groups passed, including fallback and
precondition outcomes. Old full-format replies were validated in this
test; the separate old-binary compatibility fixture is MA2518.
