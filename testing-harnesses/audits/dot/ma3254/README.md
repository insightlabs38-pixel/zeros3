# MA3254: Cancellation completes exactly the in-flight expiry unit

Separate targeted validation of the same combined maintenance
engine, `48dce868f27ac2b8c743620b0fcb17fa591d4fea`. No engine delta.
Attach the existing MA3231 cancellation witness explicitly;
the combined patch's 12-group core does not count this test.

Cancel from the test sync hook during the first expiry write.
The serial control returns the canceled error with one expired
session; the J2 grouped route returns it with 16 expired
sessions. Exactly 31 and 16 of the original 32 stay eligible,
respectively. This is expected cancellation granularity, not
an interruptible partial group or a device-power-loss result.

Normal and race produced the same two cancellation receipts.
Reproduce with `bash ma3254/run.sh`. The engine is copied as
regular bytes because its embedded producer source cannot be
a symlink in the Go test package.
