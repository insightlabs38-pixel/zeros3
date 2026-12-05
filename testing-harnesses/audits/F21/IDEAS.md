# Ideas (preserved, not done)

| ID | Idea | Why it might matter | Why not done in F21 | First experiment |
|---|---|---|---|---|
| F21-I001 | Cold-tier reservoir: hold pruned bases where a byte costs less than where arrivals land | The one byte-time case the conservation bound leaves open | Not authorised beyond step 1; needs tier prices and a signed local endpoint | Price ratio at which B turns positive, using step 1's C, net_after and hold times per arrival |
| F21-I002 | Transfer avoidance: a returning upload whose chunks a remote tier still holds | Saves network and requests, not bytes | Remote lanes not run | Signed local endpoint, re-upload of an arrival whose base was offloaded then collected vs held |
| F21-I003 | Carry coded records through repack instead of copy-through or re-encode | Saves maintenance I/O and CPU; outside the bound | Distinct question (prompt C.3); no measurement yet | Count rewrite bytes and encode CPU per pass on F20's dev trace with gc/repack every epoch |
| F21-I004 | Use protected copies (snapshots, backup roots) as bases | Already paid for, so held at zero marginal price | Needs DF38 backup lanes; must never cross a tenant or authorization boundary | Check that the optimizer plans against snapshot-only versions, and what release does to dependents |
| F21-I005 | Chain policy: hold only each line's newest pruned version and release it once the next arrival lands | Step 2 of the gate | The bound says each step is byte-negative; only I001/I002 conditions could change that | Re-run step 1's per-arrival numbers as a chain with release after use |
| F21-I006 | Per-key keep-last-N instead of package-level cleanup | Different layout, different prune set | Needs every intermediate version's member list | Reuse fetch_f21.py with all intermediates for rank <= 8 arrivals |
| F21-I007 | Full typescript members (lib/*.d.ts, tsserver, typingsInstaller) | Sampling may understate cross-key live bases | Download bound | Same lanes with every lib/ file on the 16 typescript arrivals |
| F21-I008 | Pricing sensitivity beyond `-profile archive` (hot, explicit read weights) | Read pricing can keep the optimizer off deep chains | Exploratory only | Sweep `-read-weight` on the 16 arrivals with the largest gain |
| F21-I009 | Unused-reservoir cost: holds that never get used | Step 1 counted only bases later used (hindsight) | Would only make the verdict more negative | Count pruned bases with no later same-line arrival within k months |
| F21-I010 | Multi-tenant shared bases | Separate stores cannot share bases; the bound's fourth exception | Crosses tenant boundaries; out of scope by contract | Only with an explicit engine contract for cross-tenant dedup |
