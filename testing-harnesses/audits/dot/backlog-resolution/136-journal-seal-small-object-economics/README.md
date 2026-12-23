# D44-I4 / D52-I5: current native small-object journal economics
Independent exact unmodified owner DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Older audits measured journal share at 9–19%; newer owner native default compact2 and seal semantics, legacy compact PUT and explicit grouped J2 are now distinct choices. Use ordinary native ingest of 3,000 controlled small keys (256–511-byte exact authentic CLDR/CRD snippets, user metadata), 600 overwrites and 231 deletes. Seal small pack segments, publish namespace checkpoint, measure physical allocated store/journal/log/segments on tmpfs (the actual test temporary filesystem), invoke actual existing owner journal seal eligibility and retain exact logical v1 byte identity. Reopen every one of 2,769 current bodies and 831 archived versions in all three independent configurations, exact same complete native content hashes; native deep verify passes.

| Profile | pre-seal store allocated | post-seal store allocated | pre-seal log allocated | post-seal journal allocated (all files) |
|---|---:|---:|---:|---:|
| Default compact2 | 3,977,216 | 3,825,664 | 499,712 | 675,840 |
| Legacy compact PUT | 4,243,456 | 3,969,024 | 634,880 | 688,128 |
| Explicit grouped J2 | 4,304,896 | 4,304,896 | 2,031,616 | 2,347,008 |

Modern compact2 raw journal logical bytes 498,238 vs legacy 630,843 (-21.0%), actual physical sealed data 339,968 vs 352,256; after seal whole store 3.825MB vs 3.969MB, default wins ~3.6%. Existing seal retires visibility.log allocation to one 4KiB block, retains logical original byte sequence and publishes verified compressed history. After seal journal directory is 17.7% of default store, versus 20.8% before. J2 is explicitly not sealable (native returns reason not sealable; no attempt to force). J2 journal directory is ~54.5% of its small store; this is a particular sequential local workload, not a judgment about concurrent J2 group-commit semantics or failure model.

Resolution: D44-I4's actual accounting pass is now current. Existing DF40/73 mechanisms address substantial raw log share, but directory/checkpoint and sealed metadata still material at tiny object sizes. J2 is a separate format and requires separate compatible compression/sealing design; do not apply v1 seal or remove durability checks. No new source change, no cumulative work.
