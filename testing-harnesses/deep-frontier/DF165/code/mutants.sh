#!/usr/bin/env bash
# mutants.sh: plants one defect at a time in a copy of the tree; DF165's tests must fail on each.
R=$(cd "$(dirname "$0")/../../../.." && pwd); M=$(mktemp -d); cp $R/*.go $R/go.mod $M/; cp -r $R/testdata $M/; cd $M; cp zeros3.go ok.txt
m() { [[ "$1" =~ ${ONLY:-.} ]] || return 0; cp ok.txt zeros3.go; python3 -I - "$2" "$3" <<'P' || { echo "$1: NOT PLANTED"; return; }
import sys
s=open('zeros3.go').read(); o,n=sys.argv[1:]
if s.count(o)!=1: print(s.count(o)); sys.exit(1)
open('zeros3.go','w').write(s.replace(o,n))
P
  if timeout 200 go test -run DF165 . >out 2>&1; then echo "$1: SURVIVED"; else echo "$1: caught by $(grep -oE '^--- FAIL: \w+' out | cut -c11- | tr '\n' ' ')$(grep -m1 -oE 'panic: .{0,50}|\[build failed\]' out)"; fi; }
m "no admission rule" 'found && cost/c.horizon() < 2*low' 'found && cost/c.horizon() < 0*low'
m "page CRC without its object" 'copy(b[:], id[:])
	binary.LittleEndian.PutUint64(b[12:], uint64(idx))' '_ = id'
m "evicted pages not freed" 'if hi := 8 - bits.LeadingZeros8(mask); hi-lo == n {' 'if hi := 8 - bits.LeadingZeros8(mask); hi-lo == n { return'
m "extents evicted while written" 'e.mask != 0 && e.busy == 0 && e.remoteDiskKey != keep' 'e.mask != 0 && e.remoteDiskKey != keep'
m "credit lost at restart" 'e.credit = math.Float32frombits(binary.LittleEndian.Uint32(r[16:]))' 'e.credit = 0'
m "two owners" 'syscall.Flock(int(c.index.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)' 'error(nil)'
m "clients opened side by side" 'remoteStoresMu.Lock()
	defer remoteStoresMu.Unlock()
	if v, ok := remoteStores.Load(root); ok {' 'if v, ok := remoteStores.Load(root); ok {'
m "records of a rewrite forgotten" 'rs.carryHeat(remoteSidecar{Key: key' '(&remoteStore{}).carryHeat(remoteSidecar{Key: key'
m "retired pages kept" 'rs.disk.forgetRange(rs.sideDiskID(b.side), (' '(*remoteDiskCache)(nil).forgetRange(rs.sideDiskID(b.side), ('
m "lost space not reclaimed" '	c.reclaim()
' ''
m "slot freed while written" 'if e.mask == 0 && e.busy == 0 {
		delete(c.at, e.remoteDiskKey)' 'if e.mask == 0 {
		delete(c.at, e.remoteDiskKey)'
cd /; rm -rf $M
