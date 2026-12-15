# MA4030: clean caller destination for signed ZN7 ranges

Pristine DF110/111, one producer stamp. A direct signed
authority piece now receives decoded bytes in its caller-owned
destination, instead of allocating a second output slice and
copying it. All existing checks run before the piece is
published. Whole reads and callers of the public allocating
range helper keep their old behavior. Window reuse is separate.

Four exact signed shapes, whole-byte verification, short EOF
with untouched tail, and bad destination size passed normal
and race. Existing global ZN7 and producer tests passed in their
ordinary qualification. Linux amd64/arm64 and patch inverse
verified. [MA4014](../ma4014/RESULTS.md) measured the independent
output-sized allocation saving; timing was mixed.
