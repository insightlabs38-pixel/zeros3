# DF231: one owner across servers, and the integration of DF228-DF231

Integrator of DF228-DF231. Pin research/next b6d507fd (DF224-DF227). Host 4 vCPU, 15 GiB, Go 1.27.5, loopback. MB = 10^6 bytes.
(Draft of the own slice; integration, comparison of operating modes and gates follow.)

## What was missing
A tenant whose only address is its owner's prefix (DF184) could not move, check, mend or stage a volume or tree: /root, /root/check,
/root/mend, the bulk chunk paths and /stage were refused there, because each answers or takes content by digest, and that would tell
an owner what the store holds for others. So no distributed workflow (transfer, capture send, recovery onto another server) ran for one owner.

## What was built (zeros3.go 16zn "one owner's typed roots between servers"; OPERATIONS "Owners")
- **Possession, DF220's rule extended to volumes and trees** (`ownHad`): what an owner has had is the closure (map nodes and chunks) of
  its own generations that the process looked at (a held GET, the base of an offer) and what it uploaded with bytes. Presence in the
  import walk (`rootMissing`), bulk negotiate and fetch, and mend go by it; content the store holds for others is named missing, sent,
  and stored once. In memory only: after a restart an owner sends again what it had not published.
- **Owner checks**: GET/POST /root and /root/check take only the owner's roots; a new root (or `as`) is claimed for the owner before
  anything is stored, a root of the store or another owner is not to be had. Discovery below the prefix announces volume and tree
  transfer and the bulk caps; `transfer` accepts an owner's prefix without delta sync (`discoverRootPeer`).
- **Stages below the prefix** (supplementary DF231): a stage is the owner's when its bucket is; scopes, targets, staged roots and
  snapshots must be the owner's; the list shows only the owner's. DF204 root transactions were already served (ownRoots).

## Lab (code/lab.sh, raw/lab.txt; three interleaved rounds; independent check: export at B diff -r git archive)
zeros3 itself at a2580d87 (207.3 MB, 11,345 files) then b6d507fd as generation 2; B already holds generation 1 as objects nobody owns.
- Store's address: generation 1 **8.6 MB, 0.12-0.14 s**; owner's prefix: **206.95 MB, 0.49-0.58 s**: the price of not learning
  what B holds. Generation 2 in both: **8.68 MB, 416 chunks, 0.13-0.15 s**. Exports equal git's archive in every arm.

## Proof (raw/tests.txt, raw/defects.txt)
`TestDF231OwnerTransfer` (normal, small nodes with answers cut at every place; retire-all; race): team on A to team on B, the store's
objects as adverse control (negotiate names all missing), rival gets nothing by root, digest, check, mend or stage; incremental by base;
fork as new is the owner's; an import cut after half its chunks, then B restarted: head unchanged, the interrupted generation absent,
the transfer resumes exactly; a volume; a stage committed at B and the generation sent back. 14 of 14 planted defects caught.

## Limits
Snapshots, pools, replicas, `replicate` stay refused below a prefix. Possession is per process. Not access control (DF184).
