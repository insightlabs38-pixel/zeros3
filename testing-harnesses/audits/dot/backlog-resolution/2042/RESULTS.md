# Existing native discovery on actual cross-path histories

All 1,070 selected upstream original versions were independently matched to Git tree blob identities before the native test. Three complete selected two-release source cohorts contain 593 distinct body nodes and 16 changed-body, genuinely renamed/moved targets. Oracle labels were used after native observation only, never to train or choose a base.

| Source pair | Original versions | Unique nodes | Known moves | Native shortlist hits | Options | Encodes | Current bytes | Planned bytes | Applied |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| curl 22d979400a | 342 | 182 | 5 | 5 | 501 | 256 | 1169321 | 1103614 | 5 |
| curl 69a224d6b4 | 400 | 242 | 10 | 10 | 603 | 341 | 1541465 | 1300272 | 21 |
| golang/tools ce308a945d | 328 | 169 | 1 | 1 | 195 | 22 | 686940 | 678645 | 1 |

Normal native test exit 0, full plan/application and native deep verification succeeded in all cohorts. Current discovery already found every labeled predecessor in the candidate shortlist, including file-path migration across distinct directories. Shortlist presence does not mean the predecessor wins the final plan; selected physical modes and per-target choices are retained in the panel. Current-to-planned native bytes are 3397726 → 3082531 in aggregate (~9.28% smaller). There is no evidence here for expanding the default candidate cap or adding explicit path hints. A future negative-control corpus should use changed fragments with disjoint chunk boundaries and moved code amid many similar candidates. No native patch and no new default.
