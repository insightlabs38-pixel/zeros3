# MA3720: capture one cold ZIP skeleton, not every table entry

Actual Pydantic and SQLGlot source bytes matched in ordinary/race, with
cold, warm and raw controls. The narrow candidate replaced six seeker
parses with six same-request captures per cold interior lane.
Pydantic cumulative allocations fell from 18.986 to 17.665 MB and
allocation calls from about 4,795 to 3,452 per six clips. SQLGlot calls
fell from about 3,952 to 3,706. Warm and raw paths captured nothing.
Pydantic cold time beat both repeated stock arms in two of five pairs;
SQLGlot in three of five. Sell this as a cold-allocation result only.
MA3734 qualifies the optional clean patch including signed serving.
