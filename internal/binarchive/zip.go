// Package binarchive extracts a single executable from a release archive.
//
// The Engram installer and the Axiom self-updater both download a zip on
// Windows and keep only the binary inside it. They share this one extractor so
// the rules that decide which entry is the binary live in one place.
package binarchive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
)

// MaxBinaryBytes bounds the uncompressed size of the extracted binary. A
// release binary is tens of megabytes; the bound stops a crafted archive from
// filling the disk before the size is noticed.
const MaxBinaryBytes = 512 << 20

// ExtractZipBinary reads the zip archive in r (size bytes long) and writes the
// one regular file whose base name is binaryName to outPath, executable and
// synchronized before it takes that name.
//
// The whole central directory is inspected before anything is written: an
// archive with no such file, or with more than one, is rejected, so archive
// order can never decide which candidate wins. Directories, symlinks and other
// special entries never match. On failure nothing is left at outPath.
func ExtractZipBinary(r io.ReaderAt, size int64, binaryName, outPath string) error {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return fmt.Errorf("open zip: %w", err)
	}

	var match *zip.File
	for _, entry := range zr.File {
		if filepath.Base(filepath.FromSlash(entry.Name)) != binaryName || !entry.Mode().IsRegular() {
			continue
		}
		if match != nil {
			return fmt.Errorf("binary %q appears more than once in zip archive", binaryName)
		}
		match = entry
	}
	if match == nil {
		return fmt.Errorf("binary %q not found in zip archive", binaryName)
	}
	if match.UncompressedSize64 > MaxBinaryBytes {
		return fmt.Errorf("binary %q in zip archive is %d bytes, above the %d-byte limit", binaryName, match.UncompressedSize64, MaxBinaryBytes)
	}

	rc, err := match.Open()
	if err != nil {
		return fmt.Errorf("open zip entry %q: %w", match.Name, err)
	}
	defer rc.Close()
	return writeExecutable(io.LimitReader(rc, MaxBinaryBytes), outPath)
}

// writeExecutable stages the binary beside outPath, synchronizes it and only
// then renames it into place, so a crash cannot leave the name over partial
// content. The parent is created at 0755: an install directory on PATH is not
// a private configuration directory.
func writeExecutable(r io.Reader, outPath string) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create parent dir: %w", err)
	}
	if _, err := filemerge.WriteStreamAtomic(outPath, r, 0o755); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}
