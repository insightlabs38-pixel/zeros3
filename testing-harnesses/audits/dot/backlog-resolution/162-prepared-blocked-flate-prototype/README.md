# 162: Prepared-context DEFLATE for larger records with small restart blocks

F15-I017 and DF44. Exact DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Unit160 demonstrated useful warm context compression, but repeated Go flate.Reset primes the same 32KiB match window for every block. The existing native prepared-context encoder already indexes immutable context once for independent <=4KiB records. Test reuse for blocked records using the same on-disk block table, native per-block SHA, raw fallback, DEFLATE stream limits, whole-record compression threshold and existing decoder. Test-only alternate encoder; no new format.

Fresh actual 64 distinct 64KiB source/CLDR numbers/ELF records per family, native packs each with legacy or COVER 32KiB context and both stored repair copies. For each actual pack use 4/8/16/32KiB restart blocks, three rotated paired repetitions. Fresh private compressor and fresh per-pack context index (its construction included). All 144 packs passed native full-byte verification.

| Actual holdout / context | 4K CPU old→prepared ms | 4K byte change | 8K CPU old→prepared ms | 8K byte change |
|---|---:|---:|---:|---:|
| Source / legacy | 425→130 | -2.59% | 260→150 | -2.51% |
| Source / COVER | 462→134 | -2.43% | 212→136 | -2.35% |
| JSON / legacy | 196→131 | -3.34% | 119→52 | -2.89% |
| JSON / COVER | 159→48 | -0.97% | 102→42 | -0.52% |
| ELF / legacy | 531→162 | -2.56% | 364→186 | -2.47% |
| ELF / COVER | 527→159 | -2.12% | 314→155 | -2.11% |

For 4KiB restart blocks CPU -33–71%; 8KiB -36–59% with smaller physical packs in all six controls. 16KiB mixed (source COVER -1.3% CPU, other lanes -21–37%, bytes broadly equal or smaller). 32KiB source/ELF regress CPU 12.8–15.5% despite some byte benefit; do not blindly expand. JSON COVER 32KiB is 15 bytes larger. Exact block table/payload verification and record digest unchanged as a contract, representation bytes intentionally differ.

Positive independent experiment. Narrow native prepared path only for context-present 4/8KiB restart blocks needs final actual native code, ordinary and strict-retire controls, actual worker staging deterministic bytes/reopen, race, producer identity and exact independent replay. Existing no-context / >=16KiB path unchanged. Do not accept larger block sizes yet. Reproduce with Go1.27, GOMAXPROCS=2, ZEROS3_LZRC131_ROOT and TestBacklogBlocked162. The structured sample's exact concatenation file list and bytes hashes retained; no corpus replication.
