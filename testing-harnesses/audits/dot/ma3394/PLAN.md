# MA3394: do not bind a new checkpoint to an unavailable journal cursor

The new DF104 debt trigger makes checkpoint eligibility depend on
the writer cursor. A failed commit can leave the writer state
unavailable until owner reopen. Scope a fail-closed checkpoint check
under the existing lock, without changing how writes are acknowledged
or how recovery selects frames. Defensive unit test starts from a
valid store with a deliberately unavailable source state; verify
that the previous checkpoint remains byte-identical and reads
still recover. Run existing checkpoint and import fault controls.
