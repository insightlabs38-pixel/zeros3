# Qualification

Exact patch reapplication SHA-256:
24cf262161ee135bd4d097bed7a878b9590538279ba221fe879ea51725a3d103.
Go 1.27 linux/amd64. Five forced queue scenarios pass, including a
compound enqueue, a later fence panic, and the unmodified default.
Authenticated replay after that panic contains acknowledged earlier
parts, excludes the unresolved subsequent part, and preserves the upload
whose abort never ran. The live writer refuses further writes after poison.
The targeted native race run passed existing J2 and multipart tests,
three multi-delete controls and five composed queue scenarios. Fully
selected default engine still MA167; no full suite or power-cut run.

Standalone build and vet passed.
