
### screen

| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |
|---|---|---|---|---|---|
| S1/C1 | LS.p99 -23% [-23%] (54%), 103.5->80.0; put_small.p99 -23% [-23%] (54%), 103.5->80.0 | sched_gt1ms -2%, fsync_per_put +3%, cpu_s_per_gib -3%, root_commit -13% | - | - | no |
| S1/C2 | LS.p99 -40% [-40%] (54%), 136.8->82.1; put_small.p99 -40% [-40%] (54%), 136.8->82.1 | sched_gt1ms -81%, fsync_per_put -51%, cpu_s_per_gib +3%, root_commit +84% | - | - | no |
| S1/P1 | LS.p99 -37% [-37%] (54%), 146.9->92.3; put_small.p99 -37% [-37%] (54%), 146.9->92.3 | sched_gt1ms -6%, fsync_per_put +12%, cpu_s_per_gib -1%, root_commit -55% | put_med.p99 +106% (>2x band 46%) | - | no |
| S1/P2 | LS.p99 -38% [-38%] (54%), 198.5->122.9; put_small.p99 -38% [-38%] (54%), 198.5->122.9 | sched_gt1ms -5%, fsync_per_put +11%, cpu_s_per_gib -7%, root_commit -40% | - | - | no |
| S2/C1 | LS.p99 +6% [+6%] (14%), 70.8->75.3; put_small.p99 +18% [+18%] (35%), 96.8->114.2 | sched_gt1ms +8%, fsync_per_put -3%, cpu_s_per_gib +4%, root_commit +23% | - | ingest.p99 +16%; list.p99 +19%; put_med.p99 +22% | no |
| S2/C2 | LS.p99 +6% [+6%] (14%), 61.7->65.3; put_small.p99 +24% [+24%] (35%), 82.3->102.2 | sched_gt1ms -31%, fsync_per_put -35%, cpu_s_per_gib -4%, root_commit +74% | - | - | no |
| S2/P1 | LS.p99 -46% [-46%] (14%), 57.3->30.8; put_small.p99 -50% [-50%] (35%), 87.8->43.9 | sched_gt1ms -22%, fsync_per_put +6%, cpu_s_per_gib +4%, root_commit -29% | put_med.p99 +80% (>2x band 18%) | - | no |
| S2/P2 | LS.p99 -29% [-29%] (14%), 66.1->46.7; put_small.p99 -29% [-29%] (35%), 85.6->61.0 | sched_gt1ms +12%, fsync_per_put +2%, cpu_s_per_gib +4%, root_commit -14% | ingest.p99 +46% (>2x band 10%) | - | no |
| S4/C1 | LS.p99 -13% [-13%] (11%), 128.7->111.5; put_small.p99 -11% [-11%] (10%), 171.0->151.8 | sched_gt1ms +19%, fsync_per_put +7%, cpu_s_per_gib -4%, root_commit -25%, maint_progress +34% | - | - | promote |
| S4/C2 | LS.p99 +85% [+85%] (11%), 102.2->189.4; put_small.p99 +94% [+94%] (10%), 139.1->269.1 | sched_gt1ms -20%, fsync_per_put -44%, cpu_s_per_gib +5%, root_commit +179%, maint_progress +0% | ingest.p99 +42% (>2x band 10%) | put_med.p99 +21% | no |
| S4/P1 | LS.p99 -67% [-67%] (11%), 124.5->41.2; put_small.p99 -68% [-68%] (10%), 165.8->52.8 | sched_gt1ms -22%, fsync_per_put +14%, cpu_s_per_gib +2%, root_commit -57%, maint_progress +0% | ingest.p99 +135% (>2x band 10%); put_med.p99 +223% (>2x band 13%) | - | no |
| S4/P2 | LS.p99 -40% [-40%] (11%), 97.7->58.9; put_small.p99 -46% [-46%] (10%), 141.6->77.1 | sched_gt1ms +19%, fsync_per_put +5%, cpu_s_per_gib +2%, root_commit -28%, maint_progress +7% | ingest.p99 +27% (>2x band 10%) | - | no |
| S5/C1 | put_med.p50 +18% [+18%] (6%), 17.1->20.3; put_med.p99 +11% [+11%] (70%), 52.1->58.1 | sched_gt1ms -3%, fsync_per_put +0%, cpu_s_per_gib +1%, root_commit -20% | - | - | no |
| S5/C2 | put_med.p50 +10% [+10%] (6%), 17.2->19.0; put_med.p99 -25% [-25%] (70%), 61.5->46.3 | sched_gt1ms -86%, fsync_per_put -53%, cpu_s_per_gib +2%, root_commit +721% | - | - | no |
| S5/P1 | put_med.p50 +5% [+5%] (6%), 17.1->17.9; put_med.p99 +11% [+11%] (70%), 56.6->62.6 | sched_gt1ms -4%, fsync_per_put +1%, cpu_s_per_gib +1%, root_commit -15% | - | - | no |
| S5/P2 | put_med.p50 -1% [-1%] (6%), 17.3->17.2; put_med.p99 +4% [+4%] (70%), 55.2->57.6 | sched_gt1ms -21%, fsync_per_put +0%, cpu_s_per_gib +1%, root_commit +7% | - | - | no |
| S6/C1 | put_small.p99 +36% [+36%] (61%), 8.0->10.8; fsync_per_put +4% [+4%] (6%), 0.6->0.6 | sched_gt1ms -8%, fsync_per_put +4%, cpu_s_per_gib -5%, root_commit +27% | drops | - | no |
| S6/C2 | put_small.p99 +12% [+12%] (61%), 12.0->13.4; fsync_per_put +3% [+3%] (6%), 0.6->0.6 | sched_gt1ms -23%, fsync_per_put +3%, cpu_s_per_gib -4%, root_commit +1% | - | - | no |
| S6/P1 | put_small.p99 +172% [+172%] (61%), 10.7->29.0; fsync_per_put -2% [-2%] (6%), 0.6->0.5 | sched_gt1ms -11%, fsync_per_put -2%, cpu_s_per_gib +3%, root_commit +9% | - | - | no |
| S6/P2 | put_small.p99 -4% [-4%] (61%), 11.3->10.8; fsync_per_put -4% [-4%] (6%), 0.6->0.5 | sched_gt1ms +32%, fsync_per_put -4%, cpu_s_per_gib +3%, root_commit +10% | drops | - | no |
| S7/C1 | LS.p99 -7% [-7%] (54%), 96.2->89.2; put_small.p99 -7% [-7%] (54%), 96.2->89.2 | sched_gt1ms +10%, fsync_per_put -3%, cpu_s_per_gib +7%, root_commit +7% | cpu/GiB +6.8% | - | no |
| S7/C2 | LS.p99 +36% [+36%] (54%), 96.4->131.0; put_small.p99 +36% [+36%] (54%), 96.4->131.0 | sched_gt1ms -81%, fsync_per_put -55%, cpu_s_per_gib +1%, root_commit +135% | - | - | no |
| S7/P1 | LS.p99 -66% [-66%] (54%), 121.2->41.3; put_small.p99 -66% [-66%] (54%), 121.2->41.3 | sched_gt1ms -36%, fsync_per_put +16%, cpu_s_per_gib -1%, root_commit -34% | put_med.p99 +437% (>2x band 46%) | - | no |
| S7/P2 | LS.p99 -14% [-14%] (54%), 95.0->81.6; put_small.p99 -14% [-14%] (54%), 95.0->81.6 | sched_gt1ms -2%, fsync_per_put +7%, cpu_s_per_gib -3%, root_commit -19% | - | - | no |
| S8/C1 | put_med.p50 +8% [+8%] (5%), 27.5->29.6; put_med.p99 +10% [+10%] (11%), 65.4->72.2 | sched_gt1ms +1%, fsync_per_put -1%, cpu_s_per_gib -0%, root_commit -0% | - | - | no |
| S8/C2 | put_med.p50 -20% [-20%] (5%), 28.4->22.9; put_med.p99 -5% [-5%] (11%), 73.0->69.4 | sched_gt1ms -95%, fsync_per_put -54%, cpu_s_per_gib -2%, root_commit +159% | - | - | promote |
| S8/P1 | put_med.p50 +2% [+2%] (5%), 28.0->28.4; put_med.p99 +21% [+21%] (11%), 66.1->79.7 | sched_gt1ms -11%, fsync_per_put +4%, cpu_s_per_gib +2%, root_commit +0% | - | - | no |
| S8/P2 | put_med.p50 -3% [-3%] (5%), 28.6->27.7; put_med.p99 +5% [+5%] (11%), 77.0->80.9 | sched_gt1ms -9%, fsync_per_put +1%, cpu_s_per_gib -4%, root_commit -4% | - | - | no |

### confirm

| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |
|---|---|---|---|---|---|
| S4/C1 | LS.p99 +4% [+8%, +4%, -10%] (11%), 86.3->89.1; put_small.p99 +8% [+8%, +8%, -17%] (10%), 118.8->120.9 | sched_gt1ms -1%, fsync_per_put +1%, cpu_s_per_gib -0%, root_commit -12%, maint_progress +0% | - | - | no win |
| S4/P2 | LS.p99 -33% [-37%, -33%, +6%] (11%), 161.2->107.6; put_small.p99 -37% [-38%, -37%, +0%] (10%), 211.4->141.3 | sched_gt1ms +21%, fsync_per_put +4%, cpu_s_per_gib +2%, root_commit -28%, maint_progress +0% | ingest.p99 +31% (>2x band 10%); ingest.p99 +32% (>2x band 10%); ingest.p99 +48% (>2x band 10%) | - | no win |
| S8/C2 | put_med.p50 -17% [-17%, -15%, -17%] (5%), 24.7->20.7; put_med.p99 -11% [-11%, -5%, -18%] (11%), 61.4->57.2 | sched_gt1ms -88%, fsync_per_put -54%, cpu_s_per_gib +2%, root_commit +155% | - | - | WIN |

### heldout

| cell/arm | primary: median delta [pairs] (band), B -> arm | mechanism (median delta) | guardrail breaches | Pareto (non-primary p99 beyond band) | decision |
|---|---|---|---|---|---|
| H2/C2 | LS.p99 +71% [+71%, +29%, +140%] (10%), 109.4->193.9; put_small.p99 +71% [+71%, +29%, +140%] (10%), 109.4->193.9 | sched_gt1ms -79%, fsync_per_put -55%, cpu_s_per_gib +4%, root_commit +152% | cpu/GiB +6.8%; put_med.p99 +40% (>2x band 10%) | - | no win |
| H3/C2 | LS.p99 +2% [+4%, -44%, +2%] (10%), 112.3->113.2; put_small.p99 +2% [+4%, -44%, +2%] (10%), 112.3->113.2 | sched_gt1ms -78%, fsync_per_put -52%, cpu_s_per_gib +3%, root_commit +106% | - | - | no win |
