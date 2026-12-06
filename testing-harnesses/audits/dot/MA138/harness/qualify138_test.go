package main

import "os"

// Test-only build knob, set before any writer, worker or crash subprocess.
func init() {
	switch os.Getenv("ZS_MA138_ALL_WRITERS") {
	case "legacy":
		packWriteResidents = nil
	case "credit":
		packWriteResidents = newPackResidentCredits(16)
	case "lease":
		packWriteResidents = newPackResidentCredits(16)
		packWriteResidents.lease = true
	}
}
