# MA3794: remove the temporary executable append clone

The native writer copied its completed canonical executable buffer
to append the unit table. Two writes to the same file/digest writer
left canonical bytes, file size, recipe, component IDs and exact
original replay unchanged on the native Go compiler and Windows Go PE.
Ordinary and race succeeded on both inputs.

Per five rotated ordinary pairs the native compiler allocated 125.53 MB
rather than 160.86 MB (35.33 MB less) and PE 7.66 rather than 9.91 MB
(2.24 MB less), lower than both stock controls for all five pairs on
each input. These are allocated bytes, not retained heap, disk space or
an elapsed-time gain. One stock compiler arm ran much slower than its
companion, and PE timing did not separate consistently. MA3822 carries
the clean two-slice patch with independent lifecycle controls.
