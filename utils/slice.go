package utils

func Chunk[T any](slice []T, maxChunks int) [][]T {
	if maxChunks <= 0 || len(slice) == 0 {
		return nil
	}

	if maxChunks > len(slice) {
		maxChunks = len(slice)
	}

	chunkSize := len(slice) / maxChunks
	remainder := len(slice) % maxChunks
	chunks := make([][]T, 0, maxChunks)
	start := 0

	for i := 0; i < maxChunks; i++ {
		currentChunkSize := chunkSize
		if i < remainder {
			currentChunkSize++
		}

		end := start + currentChunkSize
		chunks = append(chunks, slice[start:end:end])
		start = end
	}

	return chunks
}
