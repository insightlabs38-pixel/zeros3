# MA4600: bind local file verification to the inventory actually consumed
The verifier already calculates the digest of the inventory stream
whose rows select file checks. Require that exact stream to match the
sealed record (or registered inventory for resumption), rather than
relying only on adjacent independent head reads. Preserve those
existing rechecks, remote full proof, on-disk formats and ordering.
Test strict expected digest and length on an ordinary local artifact;
no concurrent mutation reproduction or backend change.
