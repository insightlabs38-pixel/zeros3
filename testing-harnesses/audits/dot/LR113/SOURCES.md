# Primary work and API references

- [On Scalable Integrity Checking for Secure Cloud Disks, FAST 2025](https://www.usenix.org/system/files/fast25-burke.pdf),
  §§2–4: measures integrity-tree I/O and compute separately and
  contrasts repeated structure with cold proofs. Repetition in ZeroS3
  does not permit skipping a fresh digest or a required read.
- [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/system/files/fast26-gupta.pdf),
  §§5–6: checksum placement can change allocation/I/O overhead without
  removing integrity. Here the byte-exact portable hash stays required;
  only the duplicate full-frame materialization is optional.
- [Go encoding/json Encoder documentation](https://pkg.go.dev/encoding/json#Encoder.Encode)
  specifies the trailing newline. The scratch experiment removes only
  that newline before hashing and explicitly compares canonical output,
  including special characters and nanosecond timestamps.
