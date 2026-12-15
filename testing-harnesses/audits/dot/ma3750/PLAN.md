# MA3750: distinguish recovered from outstanding native failures

The append-aware launcher carries an initial failure to the final exit
even if an explicitly appended corrected stage later completes the
original stage's gate. Re-evaluate failed markers at drain without
replaying any input. A failed process that already carries a success
marker remains a hard failure; unresolved failures remain nonzero.
Keep explicit historical failure logs and print recovered stages rather
than hiding them. Verify untouched normal append behavior, failed
duplicate suppression, exact alias recovery and hard exit preservation
in an isolated surrogate worktree.
