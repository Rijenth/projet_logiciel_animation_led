package animation_store

import (
	"Animator/internal/types"
	"sync"
)

type UniverseRange struct {
	Universe    uint16
	EntityStart uint16
	EntityEnd   uint16
}

type Pipeline struct {
	universes []UniverseRange
}

func NewPipeline(universes []UniverseRange) *Pipeline {
	return &Pipeline{universes: universes}
}

func (p *Pipeline) Execute() <-chan []types.EHubEntity {
	out := make(chan []types.EHubEntity)

	go func() {
		defer close(out)

		entityCh := make(chan types.EHubEntity, 1000)
		var wg sync.WaitGroup

		const workerCount = 10
		chunkSize := (len(p.universes) + workerCount - 1) / workerCount

		for i := 0; i < workerCount; i++ {
			start := i * chunkSize
			end := (i + 1) * chunkSize
			if end > len(p.universes) {
				end = len(p.universes)
			}
			if start >= end {
				continue
			}

			wg.Add(1)
			go func(chunk []UniverseRange) {
				defer wg.Done()
				for _, ur := range chunk {
					for id := ur.EntityStart; id <= ur.EntityEnd; id++ {
						entityCh <- types.EHubEntity{
							ID:    id,
							Color: [3]byte{255, 255, 255},
						}
					}
				}
			}(p.universes[start:end])
		}

		// Fermeture du canal après traitement
		go func() {
			wg.Wait()
			close(entityCh)
		}()

		var all []types.EHubEntity
		for e := range entityCh {
			all = append(all, e)
		}

		out <- all
	}()

	return out
}
