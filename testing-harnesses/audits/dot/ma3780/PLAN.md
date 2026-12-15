# MA3780: qualify the zero-page-cache one-read checkpoint open

The exact MA3764 reopen reduced cumulative logical bytes and allocation
with the application page cache disabled; 16 MiB unchanged. Lift the
narrow path, sharing page/row checks with the existing checker rather
than introducing another description of what a valid page means.
Keep file digest priority over row failures and leave nonzero page-cache
seeding, journal binding, namespace format and write paths unchanged.

Use the exact DF106/107 owner. Test actual sealed checkpoint adoption
and reads with application caches 0 and 16 MiB, immutable journal and
checkpoint, full digest controls, crash cuts, legacy fallback, multipart
history and damaged checkpoint handling. Seal a single clean patch with
independent producer stamp, normal/race and both Linux builds; no physical
cold-device or broad warm default improvement claim.
