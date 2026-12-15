# MA3816: cheapest exact most-recent remote read-index touch
Every parsed-index hit searches the LRU then deletes and appends, even if
the hit is already at the hot end. Test short-circuiting only that exact
condition, plus a backward search priced separately. Keep admission,
cache key/digest validation, eviction, and page verification untouched.
Compare modeled hot bursts, alternating hot keys, a uniform holdout,
and parallel same-key access after actually loading checked stub bytes.
Gate exact order/bytes and production remote-span normal/race.
