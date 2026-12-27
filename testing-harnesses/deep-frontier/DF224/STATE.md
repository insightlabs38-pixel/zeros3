# DF224 state

- Status: DF224_READY. Contributor slot 1 of group DF224-DF227; DF227 integrates, qualifies and publishes.
- Owner token: df224-1e4c1944b199. Lease RELEASED 2026-12-27 (claimed 06:15:59Z, renewed 07:05Z).
- Baseline pin: research/next a2580d871c2e4e888d3cf5f89c25d539a144a59b, engine blob ac32978f4668135edb6a7102af576b2c78bcff34 (source 82ee840a).
- Candidate: 43c5eaa344870ea730526dfb79c57397ab03325d, zeros3.go 4deb2cbba7e9b71134850bbb0559f3defd704cec,
  zeros3_df224_test.go c3e851fecf29aa6cac8a0643fcfc8fbb19931ae1. The READY commit only moves lab files to code/ and adds the report.
- Evidence: raw/tests.txt (27 focused tests, native and retired), raw/race.txt, raw/fuzz1.txt, raw/lab-*.txt, raw/puts-ab.txt, raw/cli.txt.
- No validate.sh gate run by assignment. Remaining obligations: none (integrator regenerates source map and producer sums).
