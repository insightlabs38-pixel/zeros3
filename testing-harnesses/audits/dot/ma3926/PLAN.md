# MA3926: test wide front-coded metadata prefixes without changing cuts
Compare the existing bytewise shared-prefix scan with the engine's
existing safe word-at-a-time variant, plus a guarded form that
consumes a short mixed prefix before any wide scan. Price front-coded
row emission separately from full keyed metadata tree building.
Use actual repository filenames and 64/512/3,500-byte hierarchical
key controls with sparse edits. Require identical page bytes, root
identity and deterministic ordered membership, normal/race and the
existing verified snapshot export/reopen test. No page boundary,
page digest, parser, or authentication change.
