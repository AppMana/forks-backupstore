package backupstore

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// A zero block of an incremental restore replaces the restored snapshot's
// data in that block, so the delta must hold it: on Linux fallocate allocates
// it as zeros, and on Windows the block must be allocated as well. A
// deallocated block would leave the snapshot's old data when the delta is
// folded into it.
func TestFillZerosAllocatesTheBlock(t *testing.T) {
	const block = 2 << 20
	name := filepath.Join(t.TempDir(), "delta.img")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var returned uint32
	if err := windows.DeviceIoControl(windows.Handle(f.Fd()), 0x000900c4, nil, 0, nil, 0, &returned, nil); err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(4 * block); err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt(bytes.Repeat([]byte{1}, block), block); err != nil {
		t.Fatal(err)
	}
	if err := fillZeros(f, block, block); err != nil {
		t.Fatal(err)
	}
	type rangeBuffer struct{ FileOffset, Length int64 }
	input := rangeBuffer{0, 4 * block}
	var output [4]rangeBuffer
	if err := windows.DeviceIoControl(windows.Handle(f.Fd()), 0x000940cf,
		(*byte)(unsafe.Pointer(&input)), uint32(unsafe.Sizeof(input)),
		(*byte)(unsafe.Pointer(&output[0])), uint32(unsafe.Sizeof(output)), &returned, nil); err != nil {
		t.Fatal(err)
	}
	ranges := output[:returned/uint32(unsafe.Sizeof(output[0]))]
	if len(ranges) != 1 || ranges[0].FileOffset != block || ranges[0].Length != block {
		t.Errorf("allocated ranges after fillZeros = %v, want the zero block [%d, %d)", ranges, block, 2*block)
	}
	got := make([]byte, block)
	if _, err := f.ReadAt(got, block); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, make([]byte, block)) {
		t.Error("the zero block does not read zeros")
	}
}
