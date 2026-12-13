# MA2736: raw-pricing attribution in one executable

144 full applies: two pack-size shapes, one and four workers, six
balanced blocks, and six labels. Both placebo labels dispatch the
same stock sampler/batching code. Other arms isolate the blocked
sampler, finalized batching, their combination, or the combination
with fixed-stack offsets for up to 64 records. All reports, output
identities and reopened payloads were exact. The small offset model
matched 1,920 seeded cases.

The 24-record serial pace difference is not resolved. The candidate
combination was 0.950× wall and 0.974× CPU against old-a, but old-b
alone was 0.929×/0.910×. The small-hybrid benefit is of the same
order as this placebo. The combination was 1.136× wall on small
four-worker and 1.125× on wide serial, both slower in four of six
pairs (not the predeclared five). Neither isolated feature shows a
consistent failure pattern. Keep MA2732's deployed-binary rejection;
this diagnostic does not choose a new sampler or default.
