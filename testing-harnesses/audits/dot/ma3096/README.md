# MA3096 · Exact transaction record-roster reservation

The standalone patch pre-counts already prepared records outside the
store mutex and reserves one private slot for the existing commit
unit. It changes neither record order nor durability rules.

Fifteen focused and fifteen race test groups passed, including
authenticated concurrent publication, verified seal and exact
payloads after reopen (18 authenticated journal members per run; largest unit
16–17), grouped cuts, journal failure and leader panic. Both Linux
builds and exact reapplication passed. Engine `1a2b38ce3c1767fa7ba93bb6c5c0fcf5f6f1fd59`.

Apply separately to DF94-close, not on top of another stamped patch.
MA3092 measured descriptor allocation savings, not durable throughput.
