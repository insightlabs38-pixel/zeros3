# LR817 · Price conservative versus live-frame-only compaction

LR816 found that physical seal-index bytes can inflate the current
victim threshold. Before considering any caps, run three unbounded
policies on the same independent traces: current threshold,
skip fully-live record-only groups, and use valid record-frame
bytes for the sealed denominator. The final option is experimental
and can delay cleanup of real stale frames and tombs.

After the ordinary 32 epochs, run three more compaction calls with
no new writes. Record per-call copied bytes, physical-size model,
tomb counts and independent exact replay. Keep input caps, victim
sort, and format changes out of this trial. The data do not replace
the real DF91 ext4 proof in MA2906.
