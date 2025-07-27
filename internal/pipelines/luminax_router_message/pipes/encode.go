package pipes

import (
	"Animator/internal/types"
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
)

func EncodeMessage(entities []types.EHubEntity, compressed []byte) ([]byte, error) {
	var buf bytes.Buffer

	buf.Write([]byte("eHuB"))
	buf.WriteByte(2) // type
	buf.WriteByte(0) // réservé

	if err := binary.Write(&buf, binary.LittleEndian, uint16(len(entities))); err != nil {
		log.Print("❌ erreur encodage nb entités : %w", err)
		return nil, fmt.Errorf("erreur encodage nb entités : %w", err)
	}
	if err := binary.Write(&buf, binary.LittleEndian, uint16(len(compressed))); err != nil {
		log.Print("❌ erreur encodage taille payload : %w", err)
		return nil, fmt.Errorf("erreur encodage taille payload : %w", err)
	}
	buf.Write(compressed)

	return buf.Bytes(), nil
}
