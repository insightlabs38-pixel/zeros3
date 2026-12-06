# MA214: Evidence-aware LIST skip and immutable table seek reuse
Compare page-first-key and intra-page restart evidence to the fixed
skip budget and exact MA10 retry. Keep native LIST lexical/continuation
semantics and captured view ownership. Compare clean+edited overlays,
multiple page budgets and core counts. Recheck whether reusing an already
validated and parsed persisted page saves per-seek work independently.
No format, auth or manifest scheduling change.
