package main

import (
	"context"
	"database/sql"
	"errors"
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

func checkFileExists(ctx context.Context, fileName string) (uuid.UUID, error) {
	res := uuid.Nil
	err := db.QueryRowContext(ctx, 
		`SELECT id from yas.files WHERE name = ($1)`,
		fileName,
	).Scan(&res)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	return res, err
}

func addChunkRecords(ctx context.Context, chunkInfo *[]Chunk) error {
	if len(*chunkInfo) == 0 {
        return nil
    }

    valueStrings := make([]string, 0, len(*chunkInfo))
    valueArgs := make([]any, 0, len(*chunkInfo)*5)

    for i, c := range *chunkInfo {
        base := i * 5
        valueStrings = append(valueStrings,
            fmt.Sprintf("($%d, $%d, $%d, $%d, $%d)", base+1, base+2, base+3, base+4, base+5))
        valueArgs = append(valueArgs, c.FileId, c.ChunkIndex, c.StoreLoc, c.ChunkSize, c.Checksum)
    }

	_, err := db.ExecContext(ctx,
		`DELETE FROM yas.chunks WHERE file_id = $1`,
	(*chunkInfo)[0].FileId)
	if err != nil {
		fmt.Println("File records already exist, error while overwriting")
		return err
	} else {
		fmt.Println("Successfully deleted older records")
	}

    query := `INSERT INTO yas.chunks (file_id, chunk_index, store_loc, chunk_size, checksum) VALUES ` +
        strings.Join(valueStrings, ", ")

    _, err = db.ExecContext(ctx, query, valueArgs...)
    return err
}

func retrieveChunkRecords(ctx context.Context, fileId uuid.UUID, chunkInfo *[]Chunk) error {
	if fileId == uuid.Nil {
		return fmt.Errorf("Nil UUID, Invalid")
	}
	rows, err := db.QueryContext(ctx,
		`SELECT chunk_index, store_loc, chunk_size, checksum FROM yas.chunks WHERE file_id = ($1)`,
		fileId,
	)
	if err != nil {
		return fmt.Errorf("Error while reading chunk information")
	}
	defer rows.Close()
	for rows.Next() {
		c := Chunk{FileId: fileId}
		err := rows.Scan(&c.ChunkIndex, &c.StoreLoc, &c.ChunkSize, &c.Checksum)
		if err != nil {
			return fmt.Errorf("Error while reading chunk information")
		}
		*chunkInfo = append(*chunkInfo, c)
	}
	return nil
}

