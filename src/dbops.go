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

func updateFileStatus(ctx context.Context, fileId uuid.UUID, status string, fileSize int64, numChunks int) error {
	if fileId == uuid.Nil {
		return fmt.Errorf("Nil ID")
	}
	_, err := db.ExecContext(ctx, `
		UPDATE yas.files SET status=$1, size=$2, num_chunks=$3 where ID=$4	
	`, status, fileSize, numChunks, fileId)
	return err
}
