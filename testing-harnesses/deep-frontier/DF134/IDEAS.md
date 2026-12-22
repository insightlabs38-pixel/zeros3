# DF134 ideas (beyond this mission), ranked by expected effect and evidence

1. **Read heat for the planner.** Repeated whole reads of a canonical archive cost 260 us CPU per KiB each; memory helps only while the object fits in half the
   window cache and is read every 30 s. The cost rule here already sees which manifests are expensive and repeat. A small persisted count of
   them would let the optimizer leave such objects as pins. It needs a decay rule and a price for being wrong.
2. **One replay for simultaneous whole readers.** Clients that ask for the same uncached archive at the same time each replay it. Followers could read the
   leader's blocks as they are produced. Open questions: a slow leader, cancellation, and the first byte of followers.
3. **Revalidation without a rebuild.** Expiry after 30 s makes an always hot archive replay twice a minute. Checking the stored records behind a
   block (their digests, not the replay) would keep the damage promise at a fraction of the cost; blocks would have to know their closure.
