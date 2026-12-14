# MA2861 — Exact ordinal binding when one pack spans persisted runs

Build native V2 hot and warm packs with the same body identity and
distinct physical tier keys. Write actual persisted runs that cover
one physical pack in two partial pieces and another in one piece.
Compare stock, ordered, and prefix-fence binding for cross-run
precedence, exact physical file identity, missing physical paths,
double-accounted rows, and reversed inventory fallback. This is a
compatibility holdout for MA2860, not a timing or format claim.
