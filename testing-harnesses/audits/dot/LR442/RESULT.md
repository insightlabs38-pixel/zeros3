# LR442: small-context storage improves on holdouts, latency does not qualify

**Decision: hold default and use selective training only as a diagnostic.**
Same DF69/70 format on four native stores. Existing independent / fixed
4 KiB / stock 16 KiB / 4 KiB when at most 512 eligible rows (else stock).
8,192 signed reads were exact across 64 arms after reopen, with all deep
checks passing. No cold device-cache or production latency claims.

| Real workload | Stock allocated → adaptive | Adaptive CPU, paired median | Signed p95, paired median |
|---|---:|---:|---:|
| Lua + libpng | 73,728 → 69,632 B | 1.899× | 1.192× |
| jq + Pingora | 151,552 → 139,264 B | 0.935× | 0.957× |
| Wide curl + Pingora transfer | 1,064,960 → same | 0.975× | 1.047× |
| Random bodies, same jq/Pingora sizes | 348,160 → same | 0.845× | 1.032× |

Fixed 4 KiB produced exactly the same small-pack byte result as the rule,
with Lua’s p95 still 1.148× and CPU 1.180× (both noisy). On the wide
transfer, insisting on 4 KiB used 57,344 additional allocated bytes, which
the adaptive control avoided. The two actual small-pack presets used
62 metadata/61 body records and 141 metadata/129 body records. The
matched-random branch paid for no context and stored no preset rows at
either size. These are allocation-per-file savings of one to three blocks
on the small cases, not proof that training overhead amortizes. The
wide/idle results argue against imposing the small contextual behavior.
LR443 compares inputs to the unchanged trainer, not new format choices.
