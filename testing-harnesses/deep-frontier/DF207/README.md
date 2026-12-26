# DF207: an application's generations compared, kept, and gone back to

Integrator of DF204-DF207 (integration and gates: last sections). Baseline research/next ae0cc03a (DF200-DF203, engine 9cb43f34). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. DF140, 144, 148-150, 163, 175, 176, 179, 182-188, 191, 197, 199-203, the peers' work and the current source were used. Chardonnay and Raft were not read for this;
their question, what a common decision across servers takes, is left out. perf-book was not consulted.

## What was missing (cost map on the pin)
- A capture (DF179) names one state of an application's buckets, volumes and trees. **Nothing said what differs between two of them, and nothing made an old one the present again**: it could be written out as files, and each part put back by a way of
  its own, one after the other. 105 to 145 of 112 to 162 looks at the application in between found parts of two states (below).
- `volume retain`, `tree retain` and every `-keep` took away generations that captures name; `show` reported it afterwards. One capture of a pruned series could not be kept.
- A tree's or volume's older generation could be read and forked, but not become the next one without passing its content through a batch or a composition.

## What was built (zeros3.go 16zj2; OPERATIONS "A release as a group, and back")
1. **`capture revert SERIES@N`**: all members become what they were, at one moment, by one transaction of DF204. It is a step forward: next generations with the old maps, the object versions of then, and the series' next capture, with `restores`, decided by the
   same frame. Old numbers, versions and captures stay. No content is read, sent or written.
2. **What is left is known.** The transaction is conditional on every member being exactly what one capture has: the newest, one taken first, or the one the caller expects. Otherwise nothing changes. `-plan` says what would, and why it would be refused.
3. **`capture diff`**, against another capture or the present: objects by key, trees by path with renames, volumes by range, and the bytes a store with one side lacks. It reads maps, and of these what the two do not share.
4. **`capture keep`** gives one capture a second record under a name of its own, without a copy; retention rules leave out what a capture names; `capture delete`.
5. In transactions: `restore_prefix` from a snapshot, and the condition that a prefix is what a snapshot has. `tree revert`, `volume revert`.

No format, feature or root kind is new here.

## Held out (code/HOLDOUT.md, fixed before the fetch; raw/held.jsonl; medians of 3)
plotly 5.23.0 to 5.24.0 as a tree, a 256 MiB ext4 image with notebook 7.3.0 to 7.4.0, jupyter-server 2.14.0 to 2.15.0 as objects; archives of both states, restored after the store was deleted, are equal to the inputs in every round.

| | part after part, best commands | **as a group** |
|---|---|---|
| looks that found parts of two states, forward / back | 125 of 138 / 106 of 117 | **0 of 168 / 0 of 12** |
| for how long that was possible | 1.02 / 0.78 s | - |
| the whole step, staging and commands included | 1.10 / 0.81 s | 1.13 / **0.018 s** |
| the command that decides | - | 14 / 18 ms |
| sent to go back | 9.7 MB | **0.005 MB** |
| store: before, staged, after, after going back, MB | 110.0, -, 182.6, 183.9 | 110.0, 182.3, 182.3, 182.4 |

- Going back adds 0.05 MB; the next state stays until it is pruned. Staging costs no space of its own: what it stores is what the next state needs.
- **Missed: a comparison was to take under 0.2 s and took 0.25**: unpacking had given 14 545 files another time. Afterwards every inode was looked up once instead of twice: 0.14 s (raw/confirm.jsonl, one round of the final engine, the rest as before).
- The way back found the newest capture still current, so its 18 ms hold no capture. The volume went back by `compose` in the first arm, which sends nothing either.

## Proof
- Comparisons of random histories against a full reading of both sides, 450 seeds of 112 pairs each; the listing applied to one side must give the other. This and the renames' table found two mistakes, both mine.
- Copies of the store at every step of going back, reopened: all parts and the series before, or all after. Beside a client that goes on writing, 12 times: what was left is always captured or retained, and no look finds two states.
- 31 planted defects are caught (raw/defects.txt), both storage modes, race detector (raw/tests.txt), a script over the commands, online and offline (code/cli.sh).

## Limits
- One server. Members in use are refused, so are buckets with S3 versions, more than 31 trees and volumes that differ, and a series whose members changed. A client that writes all the time makes it give up after three tries.
- "Changed" is by reference: equal bytes in other chunks count. Paths need one pass over a tree's map. Descriptors of large prefixes are read whole.
- Explicit deletion of a generation still breaks captures. One host, SIGKILL and copies at hooks, no power loss.

## Integration of DF204, DF205 and DF206
All three were READY on the common pin with released leases; merged heads d097cffe, 8b2c9989, a628c3e2. Each keeps its own report. Every line a branch added was looked for in the result; what is missing was reconciled as follows.
- **Allocations.** DF204 16zx (feature `roottxn`, `transaction` 2, row kind 16, `journal/roots-*.zrp`), DF205 had taken 16zx too and is 16zx2 (`view`, `views/`, `/_zeros3/v1/view`), DF206 16zx3 (`stage`, `/_zeros3/v1/stage`, buckets `stage-UUID`), DF207 16zj2
  (`capture` 2 in discovery). Only `roottxn` is new to the format, and only the first transaction with trees or volumes sets it.
- **Stages decide everything together.** DF206 could stage objects, trees and volumes, and had to refuse to commit them together. `stageDecidable` and `stagePublish` are gone: staged roots are participants of DF204's transaction, the staged heads its
  conditions. A crash between a generation and the stage's record cannot happen any more; DF206's test of that, and the one of the refusal, now ask for the new behaviour. `commit.root` is `commit.roots`.
- **Defect between two parts, fixed:** going back to an older generation of the same tree took over its next inode number, so numbers were given out twice, which the tree's map rules out (`TestDF207Revert`).
- **Retention against transactions:** generations published by a transaction count for the rule that spares captures (`volState.published`).
- **`revert` in the writers** of trees and volumes, made here before DF204 was ready, was taken out again: the commands use the transaction.
- The generator of the source map read 120 lines only, and the map has more now.

`TestDF207GroupLifecycle`: an application is captured and a view reads it; objects, a tree and a volume are staged, checked and committed as one; a view opened before the directories are synced shows the new state whole; going back is refused by a budget with no
generation made, then done; one state is kept, the rest pruned and collected; both go to a second server, and from there into an archive; the first store is deleted; both are exact. `TestDF207MovesBeside`: the store moves while an application goes back and forth.

| | what it is | not supported |
|---|---|---|
| capture (DF179, DF207) | the name of a state; `diff`, `keep`, `revert`, `send` | members on several servers |
| view (DF205) | the right to read one, for a time | a mount of it |
| stage (DF206) | the next one, not decided | below an owner's path; buckets with S3 versions |
| transaction (DF204) | the only place where one becomes the present | volumes or trees in use; more than 32 |

What it takes to decide between servers is left to a later group: here a capture arrives with its record last, and nothing changes in two places at one moment.

## Gates (raw/gate.txt): both clean
Commit 82a79286, engine 367e0d4c; the commits after it hold only this report. The held-out table is of engine 93df9414, whose only later change is the comparison's, its map and its stamp.
- `scripts/validate.sh fast`: exit 0, 274 s; 3107 selected, 2815 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 1154 s**; 3546 selected, 3264 pass, 282 skip; natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips.
- Measured costs of the group's 44 new tests were added, no entry changed: 306 of the 3107 that fast selects have none (9.8%, limit 10%). Not run: race lanes beyond the named tests, root-qualify, qualify.
