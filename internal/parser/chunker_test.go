package parser

import (
	"testing"
)

func TestChunker_ChunkText(t *testing.T) {
	tests := []struct {
		name       string
		chunkSize  int
		overlap    int
		text       string
		source     string
		wantCount  int
		wantFirst  string
	}{
		{
			name:      "empty text",
			chunkSize: 100,
			overlap:   10,
			text:      "",
			source:    "test.txt",
			wantCount: 0,
		},
		{
			name:      "text smaller than chunk size",
			chunkSize: 100,
			overlap:   10,
			text:      "Hello world",
			source:    "test.txt",
			wantCount: 1,
			wantFirst: "Hello world",
		},
		{
			name:      "text larger than chunk size",
			chunkSize: 50,
			overlap:   10,
			text:      "This is a longer text that should be split into multiple chunks for testing purposes.",
			source:    "test.txt",
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunker := NewChunker(tt.chunkSize, tt.overlap)
			chunks := chunker.ChunkText(tt.text, tt.source)

			if len(chunks) != tt.wantCount {
				t.Errorf("ChunkText() got %d chunks, want %d", len(chunks), tt.wantCount)
			}

			if tt.wantCount > 0 && tt.wantFirst != "" {
				if chunks[0].Text != tt.wantFirst {
					t.Errorf("ChunkText() first chunk = %q, want %q", chunks[0].Text, tt.wantFirst)
				}
			}

			for i, chunk := range chunks {
				if chunk.Source != tt.source {
					t.Errorf("chunk[%d].Source = %q, want %q", i, chunk.Source, tt.source)
				}
				if chunk.Index != i {
					t.Errorf("chunk[%d].Index = %d, want %d", i, chunk.Index, i)
				}
			}
		})
	}
}

func TestCrawlDirectory(t *testing.T) {
	files, err := CrawlDirectory("../../../docs")
	if err != nil {
		t.Skipf("Skipping test, docs directory not found: %v", err)
	}

	if len(files) == 0 {
		t.Log("No files found in docs directory")
	}

	for _, f := range files {
		if !IsSupportedFile(f) {
			t.Errorf("CrawlDirectory returned unsupported file: %s", f)
		}
	}
}

func TestIsSupportedFile(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"document.txt", true},
		{"readme.md", true},
		{"report.pdf", true},
		{"letter.docx", true},
		{"image.png", false},
		{"script.go", false},
		{"data.json", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := IsSupportedFile(tt.path); got != tt.want {
				t.Errorf("IsSupportedFile(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
