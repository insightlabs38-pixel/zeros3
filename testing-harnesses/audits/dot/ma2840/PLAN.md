# MA2840: direct-to-locator scanner transfer

The normal inventory loader avoids a full intermediate pack-entry list.
Price raw40 against the actual stock layout scanner, with both writing
preallocated native locator rows. The audit-only layout scanner changes
only row width, raw fields, marker and index-body starting offset.
Keep the source's layout, duplicate-digest and CRC checks. Verify both
against the actual on-disk packIndexWorker output before timing and,
in a second lane, use the native locator index builder and point probes.
The prototype footer deliberately isn't a valid ZeroS3 pack, and the
study does not time end-to-end inventory loading or physical read I/O.
