# MA2427: multipart list XML with no intermediate rows

The pagination improvements leave a second cost in the HTTP layer: both list handlers construct a second list of response rows, a string per printed timestamp, and for parts an extra string containing a quoted ETag. Reuse the existing fixed-order XML header and escaping rules, then emit directly from the immutable captured page. Compare the same 512-byte starting capacity and a separately measured bounded size hint. Test byte-identical raw documents for ordinary, empty, grouped, all-escaped, non-ASCII and edge timestamp values. Do not change XML schemas, routes, HTTP status or ordering.

## Result
All byte-level cases matched stock and decoded successfully, including grouped XML, special and non-ASCII characters, negative/five-digit years and millisecond precision. Existing DF68 XML and signed special-character listing passed. Five native repeats per arm:
- 1,000 ordinary upload units: 531→125 µs, 662→139 KB, 912→1 allocations. 1,000 ordinary parts: 795→225 µs, 1,102→336 KB, 2,031→2 allocations.
- In escape-heavy 1,000-unit controls, the hinted direct route cut time 45–50% and allocation 48–50%. A direct route without a useful initial buffer was slower for the escape-heavy upload case.
- Every 16-unit hinted control used less allocated heap and lower median time than stock (18–51% faster in this method test). Hints and eliminating the temporary response rows are independent effects.
These are rendering-only elapsed times. Test the direct route and better bounded capacity formula through real signed raw HTTP before qualifying; no response-time or WAN claim here.
