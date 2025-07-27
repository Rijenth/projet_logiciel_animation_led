package pipes

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"log"
)

func Compress(data []byte) ([]byte, error) {
	var gzPayload bytes.Buffer
	gz := gzip.NewWriter(&gzPayload)
	if _, err := gz.Write(data); err != nil {
		log.Print("❌ compression GZIP échouée : %w", err)
		return nil, fmt.Errorf("compression GZIP échouée : %w", err)
	}
	if err := gz.Close(); err != nil {
		log.Print("❌ fermeture GZIP échouée : %w", err)
		return nil, fmt.Errorf("fermeture GZIP échouée : %w", err)
	}
	return gzPayload.Bytes(), nil
}
