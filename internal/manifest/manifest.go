package manifest

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

const DefaultChunkSize = 512 * 1024

type Manifest struct {
	FileName    string
	FileSize    int64
	ChunkSize   int
	FileID      [32]byte
	ChunkHashes [][32]byte
}

func Generate(path string) (*Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat file: %w", err)
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("path must be a regular file")
	}

	m := &Manifest{
		FileName:  info.Name(),
		FileSize:  info.Size(),
		ChunkSize: DefaultChunkSize,
	}

	if m.FileSize > MaxChunks*DefaultChunkSize {
		return nil, fmt.Errorf("file too large")
	}
	buffer := make([]byte, DefaultChunkSize)
	var totalRead int64

	for {
		n, err := io.ReadFull(file, buffer)

		if err != nil &&
			err != io.EOF &&
			err != io.ErrUnexpectedEOF {
			return nil, fmt.Errorf("read chunk: %w", err)
		}

		if n > 0 {
			hash := sha256.Sum256(buffer[:n])
			m.ChunkHashes = append(m.ChunkHashes, hash)
			totalRead += int64(n)
		}

		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
	}

	if totalRead != m.FileSize {
		return nil, fmt.Errorf(
			"file size changed during reading: expected %d, read %d",
			m.FileSize, totalRead,
		)
	}
	m.FileID = computeFileID(m)
	return m, m.Validate()

}

func computeFileID(m *Manifest) [32]byte {
	h := sha256.New()

	var buf [8]byte

	binary.BigEndian.PutUint32(buf[:], uint32(len(m.FileName)))
	h.Write(buf[:4])

	h.Write([]byte(m.FileName))

	binary.BigEndian.PutUint64(buf[:], uint64(m.FileSize))
	h.Write(buf[:])

	binary.BigEndian.PutUint32(buf[:], uint32(m.ChunkSize))
	h.Write(buf[:4])

	for _, chunkHash := range m.ChunkHashes {
		h.Write(chunkHash[:])
	}

	var fileID [32]byte
	copy(fileID[:], h.Sum(nil))

	return fileID
}

const MaxChunks = 65536
const MaxBytes = 5 << 20

func (m *Manifest) Validate() error {
	if m == nil {
		return fmt.Errorf("nil manifest")
	}
	n := m.FileName
	if n == "" || n == "." || n == ".." || len(n) > 255 || !utf8.ValidString(n) || strings.ContainsAny(n, `/\:`) || strings.IndexFunc(n, unicode.IsControl) >= 0 {
		return fmt.Errorf("unsafe filename")
	}
	if m.FileSize < 0 || m.FileSize > MaxChunks*DefaultChunkSize || m.ChunkSize != DefaultChunkSize || int64(len(m.ChunkHashes)) != (m.FileSize+DefaultChunkSize-1)/DefaultChunkSize {
		return fmt.Errorf("invalid size or chunk count")
	}
	if computeFileID(m) != m.FileID {
		return fmt.Errorf("file ID mismatch")
	}
	return nil
}

func (m *Manifest) Size(i int) int {
	return int(min(int64(m.ChunkSize), m.FileSize-int64(i)*int64(m.ChunkSize)))
}
