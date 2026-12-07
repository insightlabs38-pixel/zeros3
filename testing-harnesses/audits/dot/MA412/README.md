# MA412: measure discovery migration, including executable fallback

**Complete, native DF24 graph fixture.** In one trusted binary, change MA395's producer table to MA411's (exact D/E differences) and, separately, simulate the changed executable identifier under the same build metadata. Reused option programs remain identical while discovery features and shortlist estimates warm again. No object or mutable cache format change.

| Upgrade lane | First new median | Feature hits | Shortlist hits | Option hits | Encodes | New wire bytes | Next warm median |
|---|---:|---:|---:|---:|---:|---:|---:|
| Table only | 88.64 ms | 10/10 | 0/8 | 18/18 | 0 | 1,317 | 4.63 ms |
| Table + executable identifier | 72.30 ms | 0/10 | 0/8 | 18/18 | 0 | 226,813 | 3.32 ms |

Three repetitions per lane; old warm medians were 4.55 and 4.16 ms. The executable lane's lower first-run time is noise, not lower logical work. Both next warm passes write zero bytes; all graph digests match. These runs simulate producer and executable identifiers, not installing a second binary or changing flags/linker provenance. An untrusted modified build can invalidate all kinds. DF28 exact regional index and warm verify also pass, together with DF45 producer identity.

Reproduce with the selected MA411 source and the included test in its native root; set MA412_PRIOR_SOURCE to reconstructed MA395 and run go test -run '^TestMA412DiscoveryMigration$' -count=1 -v.
