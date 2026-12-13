# Final DF88 audit handoff

Base: `7359d680a003548b6d5b30f6fac89a08353f1946`;
`zeros3.go` blob `534f2779a796faab95f6c4f7f47b0a513de2fa9b`.
These are audit-only candidates published to `audit/dot`; none is merged.

| Priority | Artifact | Qualified evidence |
| --- | --- | --- |
| Correctness | [MA2601](ma2601/README.md) | Lost-ack duplicate histories and changed-source upload recovery reproduced on exact stock; both fixed, including a same-ETag metadata writer. 10 focused, 6 race checks. |
| Correctness | [MA2602](ma2602/README.md) | Signed repeat sync above the 64 MiB body-limit false positive. Real 65 MiB, zero repeat upload, exact SHA and 2 versions. 3 focused, 3 race. |
| Verification | [MA2605](ma2605/README.md), [MA2611 add-on](ma2611/README.md) | Hold charge through context close; tracked retained frame outlier 12.68→4.25 MB under a 4.46 MB reservation, identical program counts. [MA2616](ma2616/README.md) measured 32-body RSS separately. |
| Verification | [MA2607](ma2607/README.md) | Admit complete groups before allocating a whole proof window. An indivisible oversized group runs alone. 4 focused, 4 race. |
| Optional wire | [MA2600](ma2600/README.md) | 65 MiB native-batch destination descriptor 91,317→386 bytes. Full source and lost-ack evidence stay full. |
| Optional planning | [MA2603](ma2603/README.md) | Reuse exact source descriptors and retain only successful digest slices in recent authority steps. 15 focused, 7 race. |

Keep [LR763](lr763/README.md)'s bounded scan/SHA pipeline
out of the default: warm signed time improved 12–15% across
two corpora; cold was mixed, and busy/one-core controls matter.
[LR764](lr764/README.md) rejects wider scalar reassociation.
[MA2604](ma2604/README.md) qualifies optional bounded speculative
staging; [MA2612](ma2612/README.md) measures three multi-MiB closures.
[MA2609](ma2609/README.md) and [MA2610](ma2610/README.md) are
exact planner experiments. [MA2614](ma2614/README.md) found only ~2 MB less full-store allocation on 194 native roots, without a clear RSS change.

Apply standalone patches only to their stated pin; MA2611 is
additive to MA2605. For integration, regenerate source/producer
stamps and validate focused, race, and both Linux builds on the
combined engine. [MA2615](ma2615/README.md) is the sealed, built
correctness bundle. Its lost-reply tests cover new versions, not the
restore of the same manifest ID. The latter can advance the journal
sequence while retaining both manifest ID and ETag. [MA2625](ma2625/README.md)
reproduced the overwrite on the sealed base, and the [MA2626 add-on](ma2626/README.md)
preserved the restore in focused and race tests. An initially absent
key still needs separate recovery coverage. No persisted-format change is proposed here.

[MA2630](ma2630/README.md) separately reproduces resurrection
after create → lost acknowledgement → intervening delete, both
with retained history and after pruning. The existing-object
sequence add-on does not cover this. Do not treat historical
rows alone as a durable absent-key fence.

[MA2632](ma2632/README.md) is the independently tested
read-only absent-create settlement policy. It preserves a
delete and settles an exact visible sibling, but intentionally
reports unknown for a commit that truly never reached the
server. Keep this separate from the compatible restore guard
unless that recovery trade is chosen explicitly.

[MA2633](ma2633/README.md) independently confirmed that stock
native namespace replication's post-commit fallback can create
a duplicate version or supersede a newer destination writer.
[LR769](lr769/README.md) recovered exact recent key-change
evidence after pruning from one bounded journal suffix scan;
it is not a production guard or a new persistent ledger.

[MA2635](ma2635/README.md) qualifies the separate read-only
namespace recovery policy in focused and race checks. It
avoids a fresh per-file replan after loss of a batch reply;
the compatibility trade is no implicit retry after an
ambiguous native commit, even if it did not reach the peer.

[MA2637](ma2637/README.md) extends the negotiated live-key
guard to ordinary native namespace commits even when the
batch reply arrives normally. This is independent of the
conservative ambiguity policies in MA2632 and MA2635.

**Combined compatible candidate:** [MA2634](ma2634/README.md)
applies after MA2622 and passed 21 focused, 12 race, and both
Linux builds, with unchanged producer closures and exact
patch reapplication. It includes the source bounds, inode
guard, compatible publication guards, and compact destination
descriptions. It deliberately does not include either
conservative policy (MA2632/MA2635), new storage formats, or
a journal-derived write fence. [LR771](lr771/README.md) sizes
the bounded journal recheck and models verified cut advances.

[Journal-recovery design notes](DF88-JOURNAL-RECOVERY-DESIGN.md)
summarize the no-new-ledger work and its remaining limits.

[MA2644](ma2644/README.md) independently adds negotiated
namespace destination projection after MA2634, with no
change to the currently selected replay policy. Its
separate combined lab build keeps full descriptors for
MA2635's acknowledgement recovery.

[MA2643](ma2643/README.md) has a separately tested directory
fallback summary and an optional CLI add-on that refuses
plain PUT when native discovery fails. Default compatibility
and native success semantics are unchanged.

[MA2651](ma2651/README.md) and [MA2652](ma2652/README.md)
are optional source-roster experiments. They lift the
incoming alias-description limit in the targeted case,
not the ordinary outgoing commit limit. [MA2654](ma2654/README.md)
qualifies an exact local split on that lab base without
changing either actual limit.

**Compatible metadata bundle:** [MA2658](ma2658/README.md)
applies after MA2634, with 16 focused, 8 race and both
static Linux builds. It folds in destination projection,
prefix hints, directory fallback reporting and safe
preflight sizing. Source-roster and retry policies remain
separate experiments.
