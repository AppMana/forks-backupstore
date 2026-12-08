package backupstore

import (
	"strings"
	"testing"
)

// Backupstore objects are named by keys with "/" separators on every OS: a
// Windows manager or replica reads and writes the same objects a Linux one does.
func TestStoreKeysUseSlashSeparators(t *testing.T) {
	const volume = "pvc-11c0d214-7679-43ca-8911-819cf9a88bea"
	volumePath := "backupstore/volumes/0e/2f/" + volume + "/"
	sf := &Backup{Name: "backup-1", VolumeName: volume}
	for name, tc := range map[string]struct{ got, want string }{
		"volume":        {getVolumePath(volume), volumePath},
		"volume config": {getVolumeFilePath(volume), volumePath + "volume.cfg"},
		"backups":       {getBackupPath(volume), volumePath + "backups/"},
		"backup config": {getBackupConfigPath("backup-1", volume), volumePath + "backups/backup_backup-1.cfg"},
		"locks":         {getLockPath(volume), volumePath + "locks/"},
		"lock":          {getLockFilePath(volume, "lock-1"), volumePath + "locks/lock-1.lck"},
		"blocks":        {getBlockPath(volume), volumePath + "blocks/"},
		"single file":   {getSingleFileBackupFilePath(sf), volumePath + BACKUP_FILES_DIRECTORY + "/" + sf.Name + ".bak"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s key = %q, want %q", name, tc.got, tc.want)
		}
		if strings.Contains(tc.got, `\`) {
			t.Errorf("%s key %q has a backslash", name, tc.got)
		}
	}
	block := getBlockFilePath(volume, "0123456789abcdef")
	if !strings.HasPrefix(block, volumePath+"blocks/") || strings.Contains(block, `\`) {
		t.Errorf("block key = %q, want it under %q with no backslash", block, volumePath+"blocks/")
	}
}
