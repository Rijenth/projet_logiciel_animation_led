package pipes

import (
	"Animator/internal/types"
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"time"
)

func SendPacket(entities []types.EHubEntity, addr *net.UDPAddr) error {
	var rawPayload bytes.Buffer

	for _, e := range entities {
		if err := binary.Write(&rawPayload, binary.LittleEndian, e.ID); err != nil {
			log.Print("binary.Write ID: ", err)
			return fmt.Errorf("binary.Write ID: %w", err)
		}
		rawPayload.Write(e.Color[:])
		rawPayload.WriteByte(e.Universe)
	}

	compressed, err := Compress(rawPayload.Bytes())
	if err != nil {
		return err
	}

	packet, err := EncodeMessage(entities, compressed)
	if err != nil {
		return err
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Print("connexion UDP échouée: ", err)
		return fmt.Errorf("connexion UDP échouée : %w", err)
	}
	defer conn.Close()

	conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if _, err := conn.Write(packet); err != nil {
		log.Print("échec envoi UDP: ", err)
		return fmt.Errorf("échec envoi UDP : %w", err)
	}

	return nil
}
