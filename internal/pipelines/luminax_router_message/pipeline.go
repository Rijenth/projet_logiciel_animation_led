package luminaxroutermessage

import (
	"Animator/internal/pipelines/luminax_router_message/pipes"
	"Animator/internal/types"
	"log"
	"net"
	"sync"
	"time"
)

const (
	MaxEntitiesPerPacket = 6000                  // Nombre de led par envoi
	PacketInterval       = 50 * time.Millisecond // 20 paquets/sec
)

type Pipeline struct {
	Entities []types.EHubEntity
	Target   net.UDPAddr
}

func NewPipeline(entities []types.EHubEntity) *Pipeline {
	return &Pipeline{
		Entities: entities,
		Target: net.UDPAddr{
			// IP:   net.IPv4(127, 0, 0, 1),
			IP:   net.IPv4zero,
			Port: 8765,
		},
	}
}

func (p *Pipeline) Execute() error {
	packets := pipes.ChunkEntities(p.Entities, MaxEntitiesPerPacket)
	var wg sync.WaitGroup

	for i, ents := range packets {
		wg.Add(1)
		go func(i int, entities []types.EHubEntity) {
			defer wg.Done()
			time.Sleep(time.Duration(i) * PacketInterval)
			if err := pipes.SendPacket(entities, &p.Target); err != nil {
				log.Printf("❌ Échec envoi du paquet %d : %v", i, err)
			} else {
				log.Printf("✅ Paquet %d envoyé (%d entités)", i, len(entities))
			}
		}(i, ents)
	}

	wg.Wait()
	return nil
}
