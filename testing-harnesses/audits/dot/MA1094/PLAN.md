# MA1094: clean bounded Brotli output allocation (staged)

Take only the two byte-exact MA1091 allocation winners; leave overlap COPY and trace recording unchanged. Size ordinary compressed blocks only after table checks and cap validation, and append aligned uncompressed spans only when their complete bytes exist. Validate native archive, signed ranges and whole output after reclaim/reopen, plus existing parallel replay and race tests. Trace-only gains are not migration or HTTP latency claims.
