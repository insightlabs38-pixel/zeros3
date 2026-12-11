# MA1160: make the legacy JSON guard answerable without a size confound

MA1157 ordinary reopen improved allocated bytes for its long-key fixture, but that fixture also had more records. Cross 600 and 1,800 operations with short and long keys to separate the two. Keep the old JSON path as arm 0; compare unguarded both-projection, a fast scanner guard based on an actually observed long key, and a coarse pre-parse legacy payload-length guard. For legitimate out-of-order or escaped cases the old decoded fields/fallback remain authoritative; a guard may decline the optimization.

Use repeated exact live-vs-reopen namespace and history dumps without loading checkpoints. Same integrated DF69/70 base; no compact binary change. Only advance a path that preserves short controls and has repeatable native allocation benefit on real long-key journals. Leave speculative heuristic/patch choices held until the receipts.
