package parser

import (
	"strings"
	"sync"
)

type Chunk struct {
	Text   string
	Source string
	Index  int
}

type Chunker struct {
	ChunkSize int
	Overlap   int
}

func NewChunker(chunkSize, overlap int) *Chunker {
	return &Chunker{
		ChunkSize: chunkSize,
		Overlap:   overlap,
	}
}

func (c *Chunker) ChunkText(text, source string) []Chunk {
	text = strings.TrimSpace(text)
	if len(text) == 0 {
		return nil
	}

	var chunks []Chunk
	start := 0
	index := 0

	for start < len(text) {
		end := start + c.ChunkSize
		if end > len(text) {
			end = len(text)
		}

		if end < len(text) {
			for end > start && text[end-1] != ' ' && text[end-1] != '\n' {
				end--
			}
			if end == start {
				end = start + c.ChunkSize
				if end > len(text) {
					end = len(text)
				}
			}
		}

		chunkText := strings.TrimSpace(text[start:end])
		if len(chunkText) > 0 {
			chunks = append(chunks, Chunk{
				Text:   chunkText,
				Source: source,
				Index:  index,
			})
			index++
		}

		start = end - c.Overlap
		if start < 0 {
			start = 0
		}
		if end >= len(text) {
			break
		}
	}

	return chunks
}

func ProcessFiles(files []string, chunker *Chunker, workers int) ([]Chunk, error) {
	type result struct {
		chunks []Chunk
		err    error
	}

	jobs := make(chan string, len(files))
	results := make(chan result, len(files))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range jobs {
				text, err := ExtractText(filePath)
				if err != nil {
					results <- result{err: err}
					continue
				}
				chunks := chunker.ChunkText(text, filePath)
				results <- result{chunks: chunks}
			}
		}()
	}

	for _, file := range files {
		jobs <- file
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var allChunks []Chunk
	for res := range results {
		if res.err != nil {
			continue
		}
		allChunks = append(allChunks, res.chunks...)
	}

	return allChunks, nil
}
