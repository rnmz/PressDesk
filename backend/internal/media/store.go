package media

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode"
	"unicode/utf8"
)

const MaxBytes int64 = 20 << 20
const MaxPDFBytes int64 = 128 << 20

// ErrInvalid identifies rejected uploads (metadata, type, size or content).
// Callers may map it to a client error; other errors are storage failures.
var ErrInvalid = errors.New("invalid upload")

type File struct {
	Key    string
	Name   string
	MIME   string
	Size   int64
	SHA256 string
}

type Store struct {
	Root  string
	Limit int64
}

func (s Store) MaxSize() int64 {
	if s.Limit > 0 && s.Limit < MaxBytes {
		return s.Limit
	}
	return MaxBytes
}

func safeKey(key string) bool {
	if len(key) != 32 {
		return false
	}
	_, err := hex.DecodeString(key)
	return err == nil
}

func (s Store) Put(src io.Reader, original string) (File, error) {
	return s.put(src, original, s.MaxSize(), "")
}

func (s Store) PutPDF(src io.Reader) (File, error) {
	return s.put(src, "issue.pdf", MaxPDFBytes, "application/pdf")
}

func (s Store) put(src io.Reader, original string, limit int64, requiredType string) (File, error) {
	name := filepath.Base(strings.TrimSpace(original))
	if name == "." || name == ".." || name == "" || len(name) > 240 || !utf8.ValidString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 || !filepath.IsAbs(s.Root) {
		return File{}, fmt.Errorf("%w: invalid file name", ErrInvalid)
	}
	if err := os.MkdirAll(s.Root, 0700); err != nil {
		return File{}, err
	}
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return File{}, err
	}
	defer root.Close()
	idBytes := make([]byte, 16)
	if _, err = rand.Read(idBytes); err != nil {
		return File{}, err
	}
	key := hex.EncodeToString(idBytes)
	temp := ".upload-" + key + ".tmp"
	f, err := root.OpenFile(temp, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return File{}, err
	}
	defer root.Remove(temp)
	prefix := make([]byte, 512)
	n, readErr := io.ReadFull(src, prefix)
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		f.Close()
		return File{}, readErr
	}
	prefix = prefix[:n]
	mediaType, _, _ := mime.ParseMediaType(http.DetectContentType(prefix))
	if requiredType != "" && mediaType != requiredType {
		f.Close()
		return File{}, fmt.Errorf("%w: unexpected file type", ErrInvalid)
	}
	if mediaType != "image/jpeg" && mediaType != "image/png" && mediaType != "image/webp" && mediaType != "application/pdf" {
		f.Close()
		return File{}, fmt.Errorf("%w: unsupported file type", ErrInvalid)
	}
	h := sha256.New()
	w := io.MultiWriter(f, h)
	if n > 0 {
		if _, err = w.Write(prefix); err != nil {
			f.Close()
			return File{}, err
		}
	}
	written, err := io.Copy(w, io.LimitReader(src, max(int64(0), limit+1-int64(n))))
	if err != nil {
		f.Close()
		return File{}, err
	}
	size := int64(n) + written
	if size == 0 || size > limit {
		f.Close()
		return File{}, fmt.Errorf("%w: file is empty or too large", ErrInvalid)
	}
	if err = validateContent(f, mediaType, size, prefix); err != nil {
		f.Close()
		return File{}, err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return File{}, err
	}
	if err = f.Close(); err != nil {
		return File{}, err
	}
	err = root.Rename(temp, key)
	if runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(6)) {
		// Root.Rename can return ERROR_INVALID_HANDLE on Windows.
		// Both names are generated internally within the open storage directory.
		err = os.Rename(filepath.Join(root.Name(), temp), filepath.Join(root.Name(), key))
	}
	if err != nil {
		return File{}, err
	}
	return File{Key: key, Name: name, MIME: mediaType, Size: size, SHA256: fmt.Sprintf("%x", h.Sum(nil))}, nil
}

func (s Store) Open(key string) (*os.File, error) {
	if !safeKey(key) || !filepath.IsAbs(s.Root) {
		return nil, os.ErrNotExist
	}
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Lstat(key)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, os.ErrNotExist
	}
	return root.Open(key)
}

func (s Store) Remove(key string) error {
	if !safeKey(key) || !filepath.IsAbs(s.Root) {
		return os.ErrNotExist
	}
	root, err := os.OpenRoot(s.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	err = root.Remove(key)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Inspect the staged file before renaming it. PDF and WebP checks are structural.
func validateContent(f *os.File, kind string, size int64, prefix []byte) error {
	invalid := fmt.Errorf("%w: invalid or truncated attachment", ErrInvalid)
	switch kind {
	case "image/png", "image/jpeg":
		cfg, _, err := image.DecodeConfig(io.NewSectionReader(f, 0, size))
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 24000000/cfg.Height {
			return invalid
		}
		if _, _, err = image.Decode(io.NewSectionReader(f, 0, size)); err != nil {
			return invalid
		}
	case "image/webp":
		if len(prefix) < 30 || int64(binary.LittleEndian.Uint32(prefix[4:8]))+8 != size {
			return invalid
		}
	case "application/pdf":
		tail := make([]byte, min(size, 1024))
		if _, err := f.ReadAt(tail, size-int64(len(tail))); err != nil {
			return err
		}
		if !bytes.HasSuffix(bytes.TrimSpace(tail), []byte("%%EOF")) {
			return invalid
		}
	}
	return nil
}
