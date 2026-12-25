# DF188 held-out plan (written before the inputs were fetched)

Development used synthetic names only (part-NNNNNN files, 1000 to 400000 rows). Held out: real trees with their names and contents, one object per regular file.

**Inputs**: Node.js v22.11.0 and v22.12.0 (nodejs.org/dist, linux-x64 tar.gz: thousands of small files below lib/node_modules and include) and
Django 5.1.3 and 5.1.4 (PyPI sdists). The pair is "what is served" and "the next release".

**Servers**: separate processes on loopback, a fresh store each: pin, candidate, pin again (A/A). Three rounds, order rotated, medians.
**Client**: one Go program for all arms; what the pin offers is used as well as it can be: CopyObject on 16 connections, DeleteObjects of 1000 keys.

**Tasks**, each on a store that holds the first release below `current/`:
1. *rename* `current/` to `v1/`. Pin: copy all, then delete all. Candidate: one transaction.
2. *publish*: the second release was put below `staging/`; it takes the place of all of `current/`, and a pointer object names it.
   Pin: copy over, delete what the new release lacks, put the pointer, delete staging. Candidate: one transaction with replace.
3. *pair* (adverse for the candidate's form): 2000 times two small objects that belong together, one client. Pin: two PUTs. Candidate: a transaction of two puts.
4. *controls*: 4000 PUTs of 1 KiB on 16 connections, then DeleteObjects of them: nothing here was meant to change.

**Measured**: wall time, server CPU (utime + stime), bytes given to write calls, requests. In one more round, not timed, a poller
lists what is served all along and counts the states that are neither before nor after (it costs CPU, so it does not run in the timed rounds). After each task every key's ETag is compared with a model; at the end a restart and `verify -deep`.

**Expected**: tasks 1 and 2: wall and CPU at most 0.1 of the pin's, bytes written at most 0.35, 0 mixed states (the pin: many). Task 3: at most 0.8 of the
wall time and 1.0 of the CPU of two PUTs. Task 4: within the pin's A/A spread or 3%.
