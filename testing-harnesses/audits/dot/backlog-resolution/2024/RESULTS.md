# Qualified independent candidate, held for timing control

All three official complete DEX versions have exact metadata and component digests, paired original stock decoder and candidate output byte equality, native negative private-range control, full normal and focused race including updated producer identity, and exact no-fuzz replay (all exit 0). Standalone DF215 patched blob a62a322af0758e5c9f4c044aa8c001dd34f37e6b, SHA256 75dcaf936cd1cfc907a64a407608afd178c91640f4b376097cb602f1b5451b34.

| Version | Stock alloc | Candidate alloc | Stock mallocs | Candidate mallocs | Stock median CPU ms | Candidate median CPU ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 2.3.0 | 110876888 | 82794936 | 325950 | 7580 | 366.836 | 527.962 |
| 2.3.1 | 110914504 | 82821800 | 326096 | 7604 | 484.588 | 1326.665 |
| 2.3.2 | 110918344 | 82823336 | 326138 | 7620 | 416.774 | 436.089 |

Allocation -25.3%, roughly -97.7% mallocs, but the three-pair CPU panels show candidate median worse (extreme host noise; do not discard adverse measurements). Keep held, not accepted, pending 2039 longer exact-binary one-thread timing control. No encoder path or generic ReaderAt behavior changed, no new format.
