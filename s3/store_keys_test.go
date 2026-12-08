package s3

import "testing"

// An S3 object key is the target's path and the backupstore key joined by "/"
// on every OS.
func TestUpdatePathJoinsKeysWithSlashes(t *testing.T) {
	d := &BackupStoreDriver{path: "backupstore"}
	for in, want := range map[string]string{
		"backupstore/volumes/0e/2f/vol/volume.cfg": "backupstore/backupstore/volumes/0e/2f/vol/volume.cfg",
		"backupstore/volumes/0e/2f/vol/locks/":     "backupstore/backupstore/volumes/0e/2f/vol/locks/",
	} {
		if got := d.updatePath(in); got != want {
			t.Errorf("updatePath(%q) = %q, want %q", in, got, want)
		}
	}
}
