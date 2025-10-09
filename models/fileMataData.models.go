package models

import "time"

type ChunkMetaData struct {
	ID    string `json:"id"`
	Index int    `json:"chunk_index"`
	Size  int64  `json:"chunk_size"`
	Hash  string `json:"chunk_hash"`
}

type FileMetaData struct {
	FileID     string          `json:"file_id"`
	FileName   string          `json:"file_name"`
	FileSize   int64           `json:"file_size"`
	NumChunks  int             `json:"num_chunks"`
	ChunkSize  int64           `json:"chunk_size"`
	Chunks     []ChunkMetaData `json:"chunks"`
	UploadTime time.Time       `json:"upload_time"`
}
