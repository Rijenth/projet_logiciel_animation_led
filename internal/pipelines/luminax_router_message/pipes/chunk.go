package pipes

import "Animator/internal/types"

func ChunkEntities(all []types.EHubEntity, chunkSize int) [][]types.EHubEntity {
	var result [][]types.EHubEntity
	for i := 0; i < len(all); i += chunkSize {
		end := i + chunkSize
		if end > len(all) {
			end = len(all)
		}
		result = append(result, all[i:end])
	}
	return result
}
