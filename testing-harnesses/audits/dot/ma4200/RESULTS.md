# MA4200: safe recovery of successful test logs across receipt promotion

A candidate log-only pending receipt records successful command,
exact input fingerprint, expected log SHA-256 and the same-directory
attempt basename, then publishes the original two-field marker.
If interrupted after recording that pending state, recover only the
matching canonical or attempt log. Atomic marker and log checks remain.
No text PASS inference, no path traversal, and no acceptance of a
runtime warning with no selected tests. Executable/build phases keep
the incumbent logic and their independent binary-proof requirements.

Eleven isolated shell cases passed, including two real SIGKILL cuts of
the inert fixture's child: before final log rename and before final
marker rename. Both recovered without rerunning the fixture command.
Before the pending receipt exists, after a command/input change,
after log modification, after actual error or missing tests, and on
an executable phase, the ordinary refusal/retry behavior remained.

No claim that this gap caused a recent runner disconnect, that a killed
compiler can resume, or that writes survive operating-system power
loss. The live audit is still using its existing verified receipt
harness. Candidate and inverse are for deliberate review, not an
unannounced change to the running serial process.
