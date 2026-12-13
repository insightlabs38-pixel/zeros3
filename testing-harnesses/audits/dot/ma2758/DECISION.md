# Portable regression for the all-live churn fix

Independently of the large MA2750/2754 harness, use a small ordinary
group log with default record framing and an 8 KiB roll target.
After reopen, it must preserve all 512 records through three passes
without rewriting healthy sealed groups. Require the test to fail
on the pinned owner engine for precisely repeated live-group
rewrites, and pass on the standalone MA2754 patch. This test uses
only existing repository test helpers, not experimental flags.
