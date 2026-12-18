package manifest

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
)

const FormatVersion = 1

type manifestJSON struct {
	Version     int      `json:"version"`
	FileName    string   `json:"file_name"`
	FileSize    int64    `json:"file_size"`
	ChunkSize   int      `json:"chunk_size"`
	FileID      string   `json:"file_id"`
	ChunkHashes []string `json:"chunk_hashes"`
}

// toJSON converts the internal manifest into its
// serializable representation.
func toJSON(m *Manifest) manifestJSON {
	hashes := make([]string, len(m.ChunkHashes))

	for i, hash := range m.ChunkHashes {
		hashes[i] = hex.EncodeToString(hash[:])
	}

	return manifestJSON{
		Version:     FormatVersion,
		FileName:    m.FileName,
		FileSize:    m.FileSize,
		ChunkSize:   m.ChunkSize,
		FileID:      hex.EncodeToString(m.FileID[:]),
		ChunkHashes: hashes,
	}
}

// Encode converts a manifest into formatted JSON bytes.
func Encode(m *Manifest) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}

	data := toJSON(m)

	return json.MarshalIndent(data, "", "    ")
}

// decodeHash converts a hexadecimal string into
// a fixed-size SHA-256 digest.
func decodeHash(value string) ([32]byte, error) {
	var hash [32]byte

	if len(value) != 64 {
		return hash, fmt.Errorf(
			"invalid hash length: expected 64, got %d",
			len(value),
		)
	}

	decoded, err := hex.DecodeString(value)
	if err != nil {
		return hash, fmt.Errorf("decode hash: %w", err)
	}

	copy(hash[:], decoded)

	return hash, nil
}

// fromJSON reconstructs the internal manifest from
// its serialized representation.
func fromJSON(data manifestJSON) (*Manifest, error) {
	if data.Version != FormatVersion {
		return nil, fmt.Errorf(
			"unsupported manifest version: %d",
			data.Version,
		)
	}

	fileID, err := decodeHash(data.FileID)
	if err != nil {
		return nil, fmt.Errorf("invalid file ID: %w", err)
	}

	hashes := make([][32]byte, len(data.ChunkHashes))

	for i, value := range data.ChunkHashes {
		hash, err := decodeHash(value)
		if err != nil {
			return nil, fmt.Errorf(
				"invalid chunk hash at index %d: %w",
				i, err,
			)
		}

		hashes[i] = hash
	}

	return &Manifest{
		FileName:    data.FileName,
		FileSize:    data.FileSize,
		ChunkSize:   data.ChunkSize,
		FileID:      fileID,
		ChunkHashes: hashes,
	}, nil
}

// Decode reconstructs a manifest from JSON bytes.
// Full semantic validation is implemented separately.
func Decode(encoded []byte) (*Manifest, error) {
	if len(encoded) > MaxBytes {
		return nil, fmt.Errorf("manifest too large")
	}
	var data manifestJSON

	err := json.Unmarshal(encoded, &data)
	if err != nil {
		return nil, fmt.Errorf("decode manifest JSON: %w", err)
	}

	m, err := fromJSON(data)
	if err != nil {
		return nil, err
	}
	if err = m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}
