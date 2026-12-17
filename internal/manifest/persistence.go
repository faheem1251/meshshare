
package manifest

import (
    "fmt"
    "os"
)

func Save(m *Manifest, path string) error {
    encoded, err := Encode(m)
    if err != nil {
        return fmt.Errorf("encode manifest: %w", err)
    }

    file, err := os.OpenFile(
        path,
        os.O_WRONLY | os.O_CREATE | os.O_EXCL,
        0644,
    )
    if err != nil {
        return fmt.Errorf("create manifest file: %w", err)
    }

    _, err = file.Write(encoded)
    if err != nil {
        file.Close()
        os.Remove(path)

        return fmt.Errorf("write manifest: %w", err)
    }

    if err := file.Close(); err != nil {
        os.Remove(path)

        return fmt.Errorf("close manifest file: %w", err)
    }

    return nil
}


func load(path string ) (m *Manifest, err error) {
	encoded, err := os.ReadFile(path)

	if err!= nil{
		return nil, fmt.Errorf("read manifest :%w " , err)
	}

	return Decode(encoded)
}