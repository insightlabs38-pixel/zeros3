# MA146: reproduce the loose-copy counterexample
A cold packed chunk can already be available as a valid, higher-priority loose copy (e.g. repair). The baseline honors that choice without doing remote reads. In an ordinary authenticated 135-record stub fixture, publish valid loose copies for alternating records and then for all. In six cold-cache repetitions each:

| Copies locally | Incumbent GETs / bytes | Unguarded hint GETs / bytes |
|---|---:|---:|
| None | 133 / 8,699,787 | 45 / 8,699,787 |
| Alternating | 67 / 5,452,118 | 45 / 8,699,787 |
| All | 0 / 0 | 43 / 8,601,483 |

Every logical verification passed, but unguarded prefetch made entirely unnecessary remote reads. Do not select it. The exact candidate guarded the preload using per-record local-file checks, logical scratch eligibility, declared length, retired status and snapshot identity. Candidate is preserved in guarded-screen.patch; result qualification pending.
