package systembackup

import (
	"strings"
	"testing"
)

// System backup keys use "/" on every OS: a Windows manager that owns a
// SystemBackup uploads it where every other node looks for it.
func TestSystemBackupKeysUseSlashSeparators(t *testing.T) {
	cfg := &Config{Name: "e2e-test-cd47a8b2", LonghornVersion: "v1.13.0"}
	root := "backupstore/system-backups/v1.13.0/e2e-test-cd47a8b2/"
	for name, tc := range map[string]struct{ got, want string }{
		"root":   {getSystemBackupURI(cfg.Name, cfg.LonghornVersion), root},
		"config": {getSystemBackupConfigURI(cfg), root + ConfigFile},
		"zip":    {getSystemBackupZipURI(cfg), root + ZipFile},
	} {
		if tc.got != tc.want {
			t.Errorf("%s key = %q, want %q", name, tc.got, tc.want)
		}
	}
	url, err := GetSystemBackupURL(cfg.Name, cfg.LonghornVersion, "s3://backupbucket@us-east-1/")
	if err != nil {
		t.Fatal(err)
	}
	if want := "s3://backupbucket@us-east-1/" + strings.TrimSuffix(root, "/"); url != want {
		t.Errorf("system backup URL = %q, want %q", url, want)
	}
}
