# MA1421: deferred-compression estimates go stale when liveness changes

DF71/72 caches a raw pack's compression estimate by tier, immutable pack ID, and codec block setting, but the input to sampling is the pack's current *live* records. In ten real verified raw-pack fixtures, the stock screening helper compared 80 pairs of marks over unchanged pack files. Cached runs read zero new sample bytes; clearing only the sample cache forced fresh reads against exactly the same post-change mark.

Fresh sampling changed the admission decision in 16/80 developmental cases: 12 skipped→admitted and 4 admitted→skipped. Nine flips held live record count, logical bytes, and stored bytes equal while changing which records were live. Example: 114 equal-size live records, same pack ID and geometry; cached saving 6.96% declined, fresh 17.55% admitted after combining with reclaimed bytes. A count-only cache key therefore would not fix the tested mismatch.

This is a selection and space/CPU efficiency finding about the stock helper, not a record integrity finding or a population rate. Before choosing a patch, reproduce retention-driven changes in a real store and cost a liveness-aware invalidation strategy. Full mark transitions can also affect duplicate locations that the existing *primary*-only usage counters do not fully describe.
