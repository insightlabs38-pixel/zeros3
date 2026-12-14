# MA3293: Qualified flat and tiny-pin proofs under one stamp

Apply the [forward patch](sealed-df9798-flat-tiny-proof.patch) to
exact DF97/98 close `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`. The
[inverse](reverse-df9798-flat-tiny-proof.patch) restores the
exact original bytes. Do not stack this with MA3276's stamp.

The bundled flat caller avoids the dependency graph when no loaded
record declares a base. The tiny-pin path avoids a private memo only
when an independently resolved pin has one piece whose length
equals the full body and fits the existing buffer. The existing
storage integrity check and full body SHA-256 remain required.
Other authority types and graphs retain their old behavior.

Six normal and six race groups passed. Original shared-frame and
multi-base order cases remain exact, including damaged histories.
The missing and mislabeled flat records retain exact diagnostics.
Both Linux architectures, producer check, exact reapplication and
inverse passed. [MA3279](../ma3279/README.md) and
[MA3291](../ma3291/README.md) independently price the two effects
in the actual deep-body phase; do not add timing gains or
extrapolate to whole-command latency or RSS.

Result engine: `3d3cddcd8cc67ddba8253e182b4d93babb6a0da9`.
