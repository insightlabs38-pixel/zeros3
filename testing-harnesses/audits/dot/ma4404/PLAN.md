# MA4404: realistic wide closure within the authority reader budget
MA4400 used an 85-node placement graph. Its signed data was correct via the
existing fallbacks, not proof of authoritative serving. Build a 53-node
four/three/three fan-in tree, separately verify the true signed authority
read counter, and compare three-tier projection byte-for-byte. No change
to authority limits or behavior.
