# LR8: Stable boundaries for immutable reference metadata

**NEGATIVE_WITH_EVIDENCE for general promotion, promising on histories with long surviving runs.** Five full papers informed three exact adaptive rules; none met the frozen retained-space gate across real histories. The study preserves reproducible candidates without changing the ZeroS3 page format or engine.

Source pin 923d85ad260e35c603cdb0a66255267dc7682605 (DF32). Native CDC and SHA-256 generate identical ordered references per lane. [FROZEN.md](FROZEN.md) names the nine real released trees used as holdouts, three ZeroS3 dev trees, plus three clearly synthetic stress histories. [SOURCES.md](SOURCES.md) covers ICFP, ICDE, NSDI and FAST texts including 2027 work.

### Retained size, all three releases

| Holdout | Best fixed, 768 rows | Digest anchors | Rolling16 | File-end anchors |
|---|---:|---:|---:|---:|
| Go | 1,372,160 B | −2.69% | −10.15% | −6.27% |
| CPython | 610,304 B | **+3.36%** | **+7.38%** | **+6.71%** |
| Kubernetes | 2,613,248 B | −28.06% | −25.08% | −29.62% |

- Required two improvements ≥8% with the third ≤2% worse. All three layouts stayed within +1.73% p95 cold metadata bytes versus stock 1,024, but cost **about 33% more p95 bytes than the actual strongest fixed control, 768**. Use stock and best-fixed denominators deliberately.
- Kubernetes's first metadata snapshot cost more with every adaptive rule; the reuse appeared on updates. With file-end cuts, the first transition writes 417,792 allocated bytes instead of 1,003,520. Best retained saving is 774,144 physical metadata bytes over the three releases (about 0.13% of the corresponding logical source bytes, not a payload ratio).
- CPython had no repeated complete leaves in the six original measured layouts: wire lengths stayed near 571 KB; extra allocation came mostly from page rounding. Real file writes on the host confirmed all ten exact wire and block charges for CPython and Kubernetes. For both families, the stock native writer produced identical root names and bytes and native replay returned identical rows across all three releases.
- Synthetic insertion/deletion saves 60–62% against best fixed; equal-length replacements make all three adaptive rules worse (+4.9–11.7%). Repeated-row results depend sharply on how boundary entropy survives: direct and rolling are both +7.16%, file ends −93.83% in that deliberately repetitive fixture. None counts toward the gate.

Exactness: 42 frozen family/layout histories, 126 builds, 129,024 matched randomly selected proof lookups plus boundary probes, and all decoded rows. A separate replay reproduced every frozen result row exactly. No compressed payload selection, signed S3 transport, really contiguous huge multipart traces, durability protocol change, or production benchmarking implied.

[Attribution and narrower caps](FOLLOWUP.md) · [Reproduce](REPRODUCE.md) · [Gate calculations](raw/gate.tsv) · [Full native receipts](raw/run.log).
