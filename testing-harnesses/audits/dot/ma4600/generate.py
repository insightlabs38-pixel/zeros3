from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
def one(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
one('checkBackupImage(dest, func(l backupInventoryLine)', 'checkBackupImage(dest, ref.InventorySHA256, -1, func(l backupInventoryLine)')
one('checkBackupImage(artifact, func(l backupInventoryLine)', 'checkBackupImage(artifact, rec.InventorySHA256, rec.InventoryBytes, func(l backupInventoryLine)')
i=s.index('func checkBackupImage(')
j=s.index('// ---- verify, list, release',i)
f=s[i:j]
f=f.replace('artifact string, fn', 'artifact, inventorySHA string, inventoryBytes int64, fn',1)
f=f.replace('_, _, err := readBackupInventory','invSum, invSize, err := readBackupInventory',1)
n=f.rfind('\treturn err\n}')
assert n>=0
f=f[:n]+'''	if err != nil {
		return err
	}
	if hex.EncodeToString(invSum[:]) != inventorySHA || inventoryBytes >= 0 && invSize != inventoryBytes {
		return errors.New("the inventory used to verify files differs from the expected one")
	}
	return nil
}
'''+f[n+len('\treturn err\n}'):]
b.write_text(s[:i]+f+s[j:])
