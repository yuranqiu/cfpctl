package store

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"strings"

	"github.com/yuranqiu/cfpctl/data"
	"github.com/yuranqiu/cfpctl/internal/validate"
)

const CacheName = "data.zip"
const MaxBytes = 16 << 20

// OpenArchive reads one GitHub snapshot without extracting untrusted paths.
func OpenArchive(raw []byte) (fs.FS, error) {
	if len(raw) > MaxBytes {
		return nil, fmt.Errorf("data archive exceeds size limit")
	}
	z, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, err
	}
	remaining := uint64(MaxBytes)
	for _, f := range z.File {
		if f.UncompressedSize64 > remaining {
			return nil, fmt.Errorf("uncompressed data exceeds size limit")
		}
		remaining -= f.UncompressedSize64
	}
	snapshot, err := fs.Sub(z, "cfpctl-data-main")
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(data.FS, ".")
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".yaml") {
			if _, err := fs.Stat(snapshot, e.Name()); err != nil {
				return nil, err
			}
		}
	}
	if result := validate.ValidateFS(snapshot); len(result.Errors) > 0 {
		return nil, fmt.Errorf("invalid conference data: %s", result.Summary())
	}
	return snapshot, nil
}
