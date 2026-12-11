# MA1162: full latest typed metadata gate with accounting repair

The MA1153 metadata port passed exact structured/flush reads but the integrated DF70 gate failed; MA1156 reproduced it on untouched source. After the independent MA1161 correction qualifies, combine it with MA1153 on bare integrated DF69/70 in a separate scratch source. Strip only the prior generated stamp hunks and regenerate deterministically. Strengthen the holdout guard to check both representation and authoritative fallback counters.

Run mixed Parquet/SST wrappers, real DB-flush trailer modes and exact signed/wire checks, DF69 replay, DF70 counters, strict producer identity, race and zero-fuzz reapplication. This is one explicit two-part portfolio, not a recommendation to upgrade or a stack atop MA1153/MA1161. Preserve both standalone scopes in the audit branch.
