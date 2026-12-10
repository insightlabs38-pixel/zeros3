# DF67 state

- Owner token: 7629fad6b5e2a1d66afa767861d580dc
- Baseline: research/next 097a411a (DF65_COMPLETE DF66_COMPLETE DF65_DF66_INTEGRATED); engine zeros3.go 971ed414…
- Lease: released (development and integration)
- Status: closed, DF67_COMPLETE DF68_COMPLETE DF67_DF68_INTEGRATED
- Candidates: DF67_READY cd30dac2 (code cf820f4c, engine a7a48485…); DF68_READY fc149ead (code f1263749, engine 68073412…). Same baseline.
- Integrated: research/df67-68-integration merges of both READY SHAs on 097a411a; combined engine zeros3.go 2d6c265f…. Conflicts only in generated content (source map, rgProducerSource), regenerated; producer sums unchanged; combined code = clean three-way union of both deltas (checked with diff3).
- Combined panel vs 097a411a (raw/integration/, 3 rounds, A/A): segment PUT wall 0.70–0.92 at 64 KiB–1 MiB, B/op down to 0.39; LIST/1000 0.55, DF68 handlers 0.10–0.64; 4 KiB c=16 PUT 1.09 vs A/A 0.93 (DF67 5-round panel: 0.97, noise).
- Qualification (integrated engine): validate.sh fast PASS (1832 pass, 260 skip, 0 failing); joint regression 958 pass, 43 skip, 0 fail (DF67 ∪ DF68 focused selections); joint targeted -race 203 pass, 16 skip, no race; static (gofmt, vet, standalone linux amd64/arm64, maps, producer sums, identity). Not run (per protocol): root-qualify, authority, authority-race.
- Prior debt, unresolved: Q60-1 heap fault and FB03 (authority hook) flakes, compared same-batch and not worsened (raw/q60-flakes.txt, raw/fb03-b4-flakes.txt; IDEAS D67-Q); B4 0/40 both.
- Next: DF69/DF70 may pin the research/next commit carrying DF67_DF68_INTEGRATED. Handoffs in DF67/IDEAS.md and DF68/IDEAS.md.
