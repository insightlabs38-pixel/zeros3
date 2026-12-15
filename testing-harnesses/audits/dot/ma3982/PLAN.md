# MA3982: namespace journal suffix output and prefix materialization
Compare the exact current sorted key return, one prefix
materialization per scan, length-exact output reservation, and
both. Use real legacy and compact J2 journals with mixed matching,
irrelevant, duplicate and strictly empty scope controls. Preserve
all parser/decode checks, sequence/offset validation, duplicate
semantics, sorted results, nil empty result and signed warm
projection paths. Time warm journal replay and allocation
separately from store creation; no scope authorization or marker
placement change.
