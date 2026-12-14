# MA3256: Move the dense-roster allocation outside Store.mu

MA3253 attributes >99% of mutex-profile waiter delay to LIST
release stacks in the contested 15 ms/32-row trace. MA3249
reduced bytes but still allocates its large array under the global
lock. Try a short, capped preliminary census on flat first pages:
sample at most 128 uploads and estimate only strongly dense
matches, then allocate up to 65,536 pointers outside Store.mu.
Reacquire and validate the bucket and select all entries from
the fresh locked view, never from the detached census. This
changes no atomic snapshot semantics and retains no cross-request
cache. Compare directly with both stock partition controls and
MA3249's inside-lock reserve; measure signed writer tails and
small/sparse holdouts before any default.
