# Sort only history keys that actually emit prune receipts
The all-protected precheck helped but scanning twice costs
when only one key is eligible. Count and select in one scan
of the request-owned history map, retaining descriptors for
selected keys; sort only those. Price direct compact record
sort and sort by index against two stocks, including rare
eligibility, all/dense selection, cutoff-only and clock steps.
Test whole actual scope and reopen. Preserve public order,
rollback, count, exact version ids and current roots.
