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
						color := [3]byte{0, 0, 0}

						//color = defineColor(ur, color)

						entityCh <- types.EHubEntity{
							ID:       id,
							Color:    color,
							Universe: uint8(ur.Universe),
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

func defineColor(ur UniverseRange, color [3]byte) [3]byte {
	if ur.Universe == 0 || ur.Universe == 1 {
		color = [3]byte{255, 0, 0} // rouge vif
	}
	if ur.Universe == 2 || ur.Universe == 3 {
		color = [3]byte{255, 50, 0} // rouge-orangé
	}
	if ur.Universe == 4 || ur.Universe == 5 {
		color = [3]byte{255, 100, 0}
	}
	if ur.Universe == 6 || ur.Universe == 7 {
		color = [3]byte{255, 150, 0}
	}
	if ur.Universe == 8 || ur.Universe == 9 {
		color = [3]byte{255, 200, 0}
	}
	if ur.Universe == 10 || ur.Universe == 11 {
		color = [3]byte{255, 255, 0} // jaune
	}
	if ur.Universe == 12 || ur.Universe == 13 {
		color = [3]byte{200, 255, 0}
	}
	if ur.Universe == 14 || ur.Universe == 15 {
		color = [3]byte{150, 255, 0}
	}
	if ur.Universe == 16 || ur.Universe == 17 {
		color = [3]byte{100, 255, 0}
	}
	if ur.Universe == 18 || ur.Universe == 19 {
		color = [3]byte{50, 255, 0}
	}
	if ur.Universe == 20 || ur.Universe == 21 {
		color = [3]byte{0, 255, 0} // vert pur
	}
	if ur.Universe == 22 || ur.Universe == 23 {
		color = [3]byte{0, 255, 50}
	}
	if ur.Universe == 24 || ur.Universe == 25 {
		color = [3]byte{0, 255, 100}
	}
	if ur.Universe == 26 || ur.Universe == 27 {
		color = [3]byte{0, 255, 150}
	}
	if ur.Universe == 28 || ur.Universe == 29 {
		color = [3]byte{0, 255, 200}
	}
	if ur.Universe == 30 || ur.Universe == 31 {
		color = [3]byte{0, 255, 255} // cyan
	}
	if ur.Universe == 32 || ur.Universe == 33 {
		color = [3]byte{0, 200, 255}
	}
	if ur.Universe == 34 || ur.Universe == 35 {
		color = [3]byte{0, 150, 255}
	}
	if ur.Universe == 36 || ur.Universe == 37 {
		color = [3]byte{0, 100, 255}
	}
	if ur.Universe == 38 || ur.Universe == 39 {
		color = [3]byte{0, 50, 255}
	}
	if ur.Universe == 40 || ur.Universe == 41 {
		color = [3]byte{0, 0, 255} // bleu
	}
	if ur.Universe == 42 || ur.Universe == 43 {
		color = [3]byte{50, 0, 255}
	}
	if ur.Universe == 44 || ur.Universe == 45 {
		color = [3]byte{100, 0, 255}
	}
	if ur.Universe == 46 || ur.Universe == 47 {
		color = [3]byte{150, 0, 255}
	}
	if ur.Universe == 48 || ur.Universe == 49 {
		color = [3]byte{200, 0, 255}
	}
	if ur.Universe == 50 || ur.Universe == 51 {
		color = [3]byte{255, 0, 255} // magenta
	}
	if ur.Universe == 52 || ur.Universe == 53 {
		color = [3]byte{255, 0, 200}
	}
	if ur.Universe == 54 || ur.Universe == 55 {
		color = [3]byte{255, 0, 150}
	}
	if ur.Universe == 56 || ur.Universe == 57 {
		color = [3]byte{255, 0, 100}
	}
	if ur.Universe == 58 || ur.Universe == 59 {
		color = [3]byte{255, 0, 50}
	}
	if ur.Universe == 60 || ur.Universe == 61 {
		color = [3]byte{128, 128, 128} // gris moyen
	}
	if ur.Universe == 62 || ur.Universe == 63 {
		color = [3]byte{64, 64, 64} // gris sombre
	}
	if ur.Universe == 64 || ur.Universe == 65 {
		color = [3]byte{255, 128, 128}
	}
	if ur.Universe == 66 || ur.Universe == 67 {
		color = [3]byte{128, 255, 128}
	}
	if ur.Universe == 68 || ur.Universe == 69 {
		color = [3]byte{128, 128, 255}
	}
	if ur.Universe == 70 || ur.Universe == 71 {
		color = [3]byte{255, 255, 255} // blanc
	}
	if ur.Universe == 72 || ur.Universe == 73 {
		color = [3]byte{200, 200, 200}
	}
	if ur.Universe == 74 || ur.Universe == 75 {
		color = [3]byte{100, 100, 100}
	}
	if ur.Universe == 76 || ur.Universe == 77 {
		color = [3]byte{50, 50, 50}
	}
	if ur.Universe == 78 || ur.Universe == 79 {
		color = [3]byte{0, 0, 0} // noir
	}
	if ur.Universe == 80 || ur.Universe == 81 {
		color = [3]byte{255, 127, 0} // orange
	}
	if ur.Universe == 82 || ur.Universe == 83 {
		color = [3]byte{127, 255, 0} // chartreuse
	}
	if ur.Universe == 84 || ur.Universe == 85 {
		color = [3]byte{0, 255, 127}
	}
	if ur.Universe == 86 || ur.Universe == 87 {
		color = [3]byte{0, 127, 255}
	}
	if ur.Universe == 88 || ur.Universe == 89 {
		color = [3]byte{127, 0, 255}
	}
	if ur.Universe == 90 || ur.Universe == 91 {
		color = [3]byte{255, 0, 127}
	}
	if ur.Universe == 92 || ur.Universe == 93 {
		color = [3]byte{255, 85, 85}
	}
	if ur.Universe == 94 || ur.Universe == 95 {
		color = [3]byte{85, 255, 85}
	}
	if ur.Universe == 96 || ur.Universe == 97 {
		color = [3]byte{85, 85, 255}
	}
	if ur.Universe == 98 || ur.Universe == 99 {
		color = [3]byte{255, 170, 0}
	}
	if ur.Universe == 100 || ur.Universe == 101 {
		color = [3]byte{0, 255, 170}
	}
	if ur.Universe == 102 || ur.Universe == 103 {
		color = [3]byte{170, 0, 255}
	}
	if ur.Universe == 104 || ur.Universe == 105 {
		color = [3]byte{255, 0, 170}
	}
	if ur.Universe == 106 || ur.Universe == 107 {
		color = [3]byte{0, 170, 255}
	}
	if ur.Universe == 108 || ur.Universe == 109 {
		color = [3]byte{170, 255, 0}
	}
	if ur.Universe == 110 || ur.Universe == 111 {
		color = [3]byte{255, 170, 170}
	}
	if ur.Universe == 112 || ur.Universe == 113 {
		color = [3]byte{170, 255, 170}
	}
	if ur.Universe == 114 || ur.Universe == 115 {
		color = [3]byte{170, 170, 255}
	}
	if ur.Universe == 116 || ur.Universe == 117 {
		color = [3]byte{210, 210, 210}
	}
	if ur.Universe == 118 || ur.Universe == 119 {
		color = [3]byte{100, 100, 200}
	}
	if ur.Universe == 120 || ur.Universe == 121 {
		color = [3]byte{200, 100, 100}
	}
	if ur.Universe == 122 || ur.Universe == 123 {
		color = [3]byte{100, 200, 100}
	}
	if ur.Universe == 124 || ur.Universe == 125 {
		color = [3]byte{200, 200, 100}
	}
	if ur.Universe == 126 || ur.Universe == 127 {
		color = [3]byte{100, 200, 200}
	}

	return color
}
