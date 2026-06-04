package main

import (
	"context"
	"fmt"
	"strings"
	"github.com/google/uuid"
)

func initializeFile(ctx context.Context, fileName string) (uuid.UUID, error) {
	var id uuid.UUID
    err := db.QueryRowContext(ctx,
        `INSERT INTO yas.files (name) VALUES ($1) RETURNING id`,
        fileName,
    ).Scan(&id)
    if err != nil {
        return uuid.Nil, err
    }
    return id, nil
}

func getFileStatus(ctx context.Context, fileId uuid.UUID) (File, error) {
	if fileId == uuid.Nil {
		return File{}, fmt.Errorf("Nil UUID, invalid")
	}
	fmt.Printf("Checking for file %v\n", fileId)
	var file File
	err := db.QueryRowContext(ctx,
		`SELECT id, name, size, num_chunks, status, created_at FROM yas.files WHERE id = ($1) LIMIT 1`,
		fileId,
	).Scan(&file.FileId, &file.Name, &file.Size, &file.NumChunks, &file.Status, &file.CreatedAt)
	if err != nil {
		return File{}, err
	}
	return file, nil
}

func updateFileStatus(ctx context.Context, fileId uuid.UUID, status string, fileSize int64, numChunks int) error {
	if fileId == uuid.Nil {
		return fmt.Errorf("Nil ID")
	}
	_, err := db.ExecContext(ctx,
		`UPDATE yas.files SET status=$1, size=$2, num_chunks=$3 where ID=$4`,
		status, fileSize, numChunks, fileId)
	return err
}

func checkFileExists(ctx context.Context, fileName string) bool {
	res := 0
	err := db.QueryRowContext(ctx, 
		`SELECT 1 from yas.files WHERE name = ($1`,
		fileName,
	).Scan(&res)
	if err != nil {
		return true
	}
	return res == 1 
}

func addChunks(ctx context.Context, fileId uuid.UUID, chunkInfo *[]Chunk) error {
	if len(*chunkInfo) == 0 {
        return nil
    }

    valueStrings := make([]string, 0, len(*chunkInfo))
    valueArgs := make([]any, 0, len(*chunkInfo)*4)

    for i, c := range *chunkInfo {
        base := i * 4
        valueStrings = append(valueStrings,
            fmt.Sprintf("($%d, $%d, $%d, $%d)", base+1, base+2, base+3, base+4))
        valueArgs = append(valueArgs, fileId, c.chunkindex, c.chunkpath, c.checksum)
    }

    query := `INSERT INTO yas.chunks (file_id, chunk_index, store_loc, checksum) VALUES ` +
        strings.Join(valueStrings, ", ")

    _, err := db.ExecContext(ctx, query, valueArgs...)
    return err
}


