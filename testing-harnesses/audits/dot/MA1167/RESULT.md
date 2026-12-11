# MA1167: reuse bounded pack-index scratch

**Decision: hold on ordinary packs.** The optional screen kept the same
index parser, checksum, duplicate check, ordered rows, selected pack
identities, probe counters, and basename check; above the 16,384-record
reuse cap it used the original loader.

| Index scope | Paired CPU median | Paired allocation median |
|---|---:|---:|
| 37 records, isolated | 0.619× | 0.133× |
| 4,096 records, isolated | 0.474× | 0.035× |
| 19,000 record fallback | 0.945× | 1.000× |
| Native 20-pack probe | 1.023× | 0.993× |

Each test used four alternating pairs. The above-cap path is the same
implementation, so its CPU difference is a control on noise, not a gain.
The 20-pack native CPU range was 0.955–3.126×; four native pairs retained
the same six choices and 10,493,259 probe bytes. Exact structural row
checks, valid names/rejected aliases and deep store Verify passed.
The microbenchmark gain does not carry to ordinary maintenance when
compression work dominates. MA1169 measures an independent native
high-density case before considering a scoped candidate.
