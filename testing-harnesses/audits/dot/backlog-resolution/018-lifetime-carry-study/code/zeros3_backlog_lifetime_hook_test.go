//go:build df85lab

package main

// DF101 lifetime-class arm for the DF85 lab (needs carryclass.patch.txt in the engine tree and the DF85 lab
// built with df85PrePass called before every pass; life.sh does both). DF101_CLASS:
//   arrival (default) no classes: today's carry order
//   curhist           records of current versions vs records reachable only from history/snapshots
import (
	"encoding/hex"
	"os"
	"time"
)

func df85Advance(time.Duration) {}

func runRepackDefault(dir string) (RepackResult, error) {
	return repackStore(dir, repackOptions{Tier: "all", TargetBytes: defaultPackTargetBytes, MaxLivePercent: defaultRepackMaxLivePercent,
		Compress: true, RawMinBenefit: archiveMinBenefit})
}

func df85Due(rep *MaintReport) string {
	if rep.RotateDue == nil {
		return ""
	}
	return "\tdue_in=" + time.Until(*rep.RotateDue).Round(time.Minute).String()
}

func df85PrePass(l *df85Lab) {
	mode := os.Getenv("DF101_CLASS")
	backlogCarryGuard = mode == "guarded"
	if mode != "curhist" && mode != "guarded" {
		backlogCarryClass = nil
		return
	}
	cur := map[[32]byte]bool{}
	for key := range l.hist {
		obj, err := l.s.lookupObject("b", key)
		mustOK(l.t, err)
		cur[obj.manifestSHA256] = true
		man, err := l.s.readVerifiedManifest(obj.manifestUUID, obj.manifestSHA256)
		mustOK(l.t, err)
		for _, c := range man.Chunks {
			var sum [32]byte
			hex.Decode(sum[:], []byte(c.SHA256))
			cur[sum] = true
		}
	}
	backlogCarryClass = func(sum [32]byte) int {
		if cur[sum] {
			return 0
		}
		return 1
	}
}
