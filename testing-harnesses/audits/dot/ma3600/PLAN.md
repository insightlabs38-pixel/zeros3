# Eliminate multipart XML row materialization on current owner
The existing DF68 direct XML append is already present. Its
handlers still build second typed row slices and one timestamp
string each, then append those into the output buffer.
Encode immutable page pointers directly with the same schema
header, fixed tags, appendISO8601 and escaping. Keep the
single full response write. Compare separate bounded initial
capacity as a third arm plus repeat stock. Exercise real
signed raw bodies with dense, late, small and escaping-heavy
pages, including exact part ETag quoting. This prices current
engine wrappers, not an old encoding/xml-to-direct result.
