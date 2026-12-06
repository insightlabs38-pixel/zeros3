- A prefix/pair index is not justified yet; flat top-k keeps upload writes
  untouched while reducing sort work. Revisit only with lock tail measurements.
- Scope next to existing native multipart assembly, where physical read
  locality and chunk boundaries are separate and should be measured separately.
