# Independent native patch #278: linear portable archive dependency traversal
Exact DF187 embedded portable Python reader. Replace repeatedly traversed recursive DFS with explicit active/done sets and stack, preserve identical base-first deterministic order of actual immutable dependency DAG, each vertex and edge visited once. Existing dependency availability and content verification unchanged; no archive format change. 
Actual 6/12/18 native archives, each successor references all previous bases; exact order, complete native source/archive deep, exact actual portable selected body and full verification. Final three order calls: 6 archives .049→.072ms (small overhead); 12 archives1.410→.083ms; 18 archives94.535→.142ms (~664× order-only, not whole extraction). Initial 18 archives89.405→.129ms; final race 105.081→.299ms. Focused normal/race, producer identity, no-fuzz exact source replay passed; not entire authority gate. Independent of #276 occurrence correction; future integration must preserve both.


Exact original historical artifact sha256: cf8cef15726453b65393183f924bc81b22e7809b80d95c47cffc58cda78b8f97. Independent study or checkpoint; not a cumulative patch.
