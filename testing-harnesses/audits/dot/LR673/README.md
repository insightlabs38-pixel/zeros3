# LR673: reserve historical slots without losing the score leaders
Use LR671's exact wide-release cohort and four-candidate budget. Keep
the global top three or two, reserve one or two slots for distinct
historical candidates, then backfill. A fourth ablation reserves one
slot only if its sketch score is within two points of the leader.
All alternative native envelopes restored exact bytes; no change made
to deployment or production ranking.

One reserved slot and the score-guarded slot picked the same sizes in
all 33 evaluable cases as ordinary score ordering. Two reserved slots
preserved the two valuable same-release nginx choices that strict
history-first missed, but lost net 274 B on curl, like history-first.
There is no demonstrated improvement here to pay for an age policy.
