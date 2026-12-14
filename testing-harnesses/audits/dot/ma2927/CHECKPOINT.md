# MA2927 · Native normal closure proof

Clean standalone release code closes all of this Store's grouped
descriptors deterministically, including with the closed Store
still retained. The ext4 fixture held 256 real groups. A separate
live peer retained its own handles and served exact signed reads.
All 88 signed ranges matched. Concurrent readers either completed
their open read or saw the grouped closed-state error; subsequent
refresh did not reopen files. Existing normal groups and producer
identity passed. Race and Linux architecture checks remain.
