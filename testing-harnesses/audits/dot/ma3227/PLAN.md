# MA3227: Move detached roster construction out of the writer lock

Compare the admitted MA3224 arena capture to copying only immutable
identity headers under Store.mu, then sorting and copying key bytes
outside it. Account for extra transient header storage. Preserve the
exact captured snapshot while a test changes membership after capture.
Use real release paths and a many-tenant scale control; compare native
lock-hold and total cost separately. No cache publication or signed
writer impact is claimed from this method experiment.
