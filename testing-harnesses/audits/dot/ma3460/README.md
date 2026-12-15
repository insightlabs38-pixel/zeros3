# MA3460: catch mistyped native selectors before invoking Go
Validate new literal stage selectors against the source test names,
including an explicit count of the new stage's own witnesses.
The recorded checks found both witnesses in all four repaired transfer
stages and rejected the original typo. Existing exact native receipts
are still mandatory: this is a static preflight, not qualification.
Expanded or subtest selectors need the appropriate explicit check.
