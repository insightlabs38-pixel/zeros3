# MA4550: compare wire-backed seek tables against parsed structs

Read the same native pack-generated index bytes as MA4544. Retain a
payload start every 1, 4 or 16 entries, search the immutable wire headers,
and check every hit, holes and terminal bound against the stock parser.
Measure lookup and parse separately in rotated equal-work trials. Compare
owned slice bytes independently. This is a read-only morphology probe;
promotion requires a clean patch, bounded accounting and signed controls.
