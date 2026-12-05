# Retention model

## Four different things that can be "kept"
| What | Example | Who pays | F21 status |
|---|---|---|---|
| Physical content past its last reference | a reservoir of pruned natural bases, a GC grace pool | optional bytes x time, plus their closure once used | measured (step 1) |
| Derived information | plan cache, sketches, delta options, statistics | small artifacts; cannot rebuild a base (F20-010) | F20 (not repeated) |
| Layout without dead bytes | carrying live coded records, packs or a dictionary in place instead of rewriting | rewrite I/O and re-encode CPU avoided; may strand space | not measured (excluded) |
| Mandatory protection | history inside the retention policy, snapshots, backup roots, authority closure | owner's retention contract; never optional | not priced as reservoir |

## The conservation bound (one store, one price per byte)
Let L be what is live when an arrival v lands, b a dead candidate base, and cost(x | Y) the stored bytes of x when
everything in Y is available as a base. Without a reservoir the store holds L, then L + v: the arrival costs
cost(v | L). With one it holds L + b, then L + b + v: holding costs C = cost(b | L) and the arrival
cost(v | L, b). After the arrival the difference between the two stores is

    net_after = cost(v | L) - cost(b | L) - cost(v | L, b)    (A1 - R1 in STEP1_RULES.md)

For a coder that can take any stored object as a base and chain deltas, cost(v | L) <= cost(b | L) + cost(v | L, b):
"rebuild b from L, then v from b" is itself a way to rebuild v from L. For content-addressed chunks it holds exactly:
the chunks v reuses from b but not from L are a subset of the chunks of b not in L, which is what holding b costs.
So net_after <= 0 and C >= 0, and the byte-time balance B = net_after * T_after - C * T_before <= 0 for every
arrival, every hold time and every number of later arrivals (a second arrival can use the first as its base just as
well). A reservoir in the same store cannot lower stored bytes or byte-time; it pays the arrival's cost early and adds
the part of b the arrival does not share.

What can still pay, and is outside the bound:
1. A price difference: the held copy costs less per byte than the arrival would (a colder tier for the reservoir
   while arrivals land hot), or costs nothing because it is protected anyway (a backup or snapshot root; then b is
   live, not a reservoir entry, and the optimizer may already use it).
2. Work, not bytes: avoided upload or download of chunks a remote tier still holds, avoided encode CPU, shorter read
   chains. Step 1 measured CPU only, and retention cost more of it (see README).
3. Coder imperfection: a window, depth or discovery limit that keeps the live coder from reaching what a chain
   through b reaches. Step 1 tests this empirically (net_after per arrival) and with an independent LZMA coder.
4. Several stores or tenants that cannot share bases (not modelled; F21 crosses no tenant boundary).

## Where the F20 lead went wrong
The gate's first clause compares arrival bytes only, (a) the natural base against (b) the best live base. That
difference is real: over 96 arrivals the natural base makes them 34% cheaper to store than the best live base
(11.3 MB of 33.4 MB; 3.8% of their 296.7 MB of changed bytes), so clause 1 alone would not have stopped. But it is
paid for in advance: holding b costs 32.9 MB given what is live, about what coding the arrivals against the live
lines costs (33.4 MB), because b and v are near copies. Per arrival the saving was 0.40x of the holding cost at the
median and 0.94x at most; after the arrival the reservoir store was larger in all 96 (net_after <= -20 KiB). The
second clause (byte-time) decides, as the bound says it must (`raw/step1/eval/`).
