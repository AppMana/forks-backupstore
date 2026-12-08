package backupbackingimage

import (
	"strings"
	"testing"
)

// Backing image keys use "/" on every OS.
func TestBackingImageKeysUseSlashSeparators(t *testing.T) {
	root := "backupstore/backing-images/backing-images/bi-1/"
	for name, tc := range map[string]struct{ got, want string }{
		"backing image": {getBackingImagePath("bi-1"), root},
		"config":        {getBackingImageFilePath("bi-1"), root + BackingImageConfigFile},
		"blocks":        {getBackingImageBlockPath(), "backupstore/backing-images/blocks/"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s key = %q, want %q", name, tc.got, tc.want)
		}
	}
	block := getBackingImageBlockFilePath("0123456789abcdef")
	if !strings.HasPrefix(block, "backupstore/backing-images/blocks/") || strings.Contains(block, `\`) {
		t.Errorf("block key = %q, want it under backupstore/backing-images/blocks/ with no backslash", block)
	}
}
