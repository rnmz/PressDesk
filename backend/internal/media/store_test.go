package media

import (
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var tinyPNG, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")

func TestStoreAtomicFileLifecycle(t *testing.T) {
	store := Store{Root: t.TempDir()}
	file, err := store.Put(bytes.NewReader(tinyPNG), " макет.png ")
	if err != nil {
		t.Fatal(err)
	}
	if file.MIME != "image/png" || file.Size != int64(len(tinyPNG)) || file.Name != "макет.png" || len(file.SHA256) != 64 {
		t.Fatalf("unexpected metadata: %+v", file)
	}
	f, err := store.Open(file.Key)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]byte, len(tinyPNG))
	if _, err = f.Read(got); err != nil || !bytes.Equal(got, tinyPNG) {
		t.Fatalf("file content mismatch: %v", err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = store.Open("../escape"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unsafe key accepted")
	}
	if err = store.Remove(file.Key); err != nil {
		t.Fatal(err)
	}
}

func TestStoreRejectsUnsupportedAndOversizedFiles(t *testing.T) {
	store := Store{Root: t.TempDir()}
	for _, bad := range [][]byte{tinyPNG[:len(tinyPNG)-5], []byte("%PDF-1.4\ntruncated"), []byte("RIFF0000WEBPVP8 ")} {
		if _, err := store.Put(bytes.NewReader(bad), "test"); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted truncated attachment or wrong error class: %v", err)
		}
	}
	if _, err := store.Put(strings.NewReader("text"), "note.txt"); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted text file")
	}
	if _, err := store.Put(strings.NewReader("text"), ".."); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted dot-dot file name")
	}
	if _, err := store.Put(io.MultiReader(bytes.NewReader(tinyPNG), strings.NewReader(strings.Repeat("x", int(MaxBytes)))), "large.png"); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted oversized upload")
	}
}

func TestStoreEnforcesConfiguredLimit(t *testing.T) {
	store := Store{Root: t.TempDir(), Limit: int64(len(tinyPNG) - 1)}
	if _, err := store.Put(bytes.NewReader(tinyPNG), "image.png"); err == nil {
		t.Fatal("accepted file above configured limit")
	}
	store.Limit = int64(len(tinyPNG))
	if _, err := store.Put(bytes.NewReader(tinyPNG), "image.png"); err != nil {
		t.Fatal("rejected file at configured limit:", err)
	}
}

func TestStoreRejectsSymlink(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, tinyPNG, 0600); err != nil {
		t.Fatal(err)
	}
	key := strings.Repeat("a", 32)
	if err := os.Symlink(outside, filepath.Join(root, key)); err != nil {
		t.Skip("symlink creation unavailable:", err)
	}
	if f, err := (Store{Root: root}).Open(key); err == nil {
		f.Close()
		t.Fatal("opened symlink")
	}
}
