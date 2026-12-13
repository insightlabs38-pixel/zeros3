# Skip sorting only when no record group can be rewritten

Start from the sealed MA2754 full-group guard. Preserve its exact
predicate, damage accounting and full ascending traversal whenever
a rewrite exists. The candidate first checks unsorted groups and
can stop on the first eligible victim. With none, it avoids all
key-sort materialization. Test no-op and the two multi-generation
physical record histories with exact final reports/group bytes
and reopens. Timed held selection is not full compaction time;
reject a repeatable whole-path loss in either rewrite control.
