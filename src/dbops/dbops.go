package dbops 

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"fmt"
	"strings"
	"github.com/google/uuid"
	"yas/types"
)

var Db *sql.DB

func InitializeFile(ctx context.Context, fileName string) (uuid.UUID, error) {
	var id uuid.UUID
    err := Db.QueryRowContext(ctx,
        `INSERT INTO yas.files (name) VALUES ($1) RETURNING id`,
        fileName,
    ).Scan(&id)
    if err != nil {
        return uuid.Nil, err
    }
    return id, nil
}

func GetFileStatus(ctx context.Context, fileId uuid.UUID) (types.File, error) {
	if fileId == uuid.Nil {
		return types.File{}, fmt.Errorf("Nil UUID, invalid")
	}
	slog.Info("Checking for file", "fileId", fileId)
	var file types.File
	err := Db.QueryRowContext(ctx,
		`SELECT id, name, size, num_chunks, status, created_at FROM yas.files WHERE id = ($1) LIMIT 1`,
		fileId,
	).Scan(&file.FileId, &file.Name, &file.Size, &file.NumChunks, &file.Status, &file.CreatedAt)
	if err != nil {
		return types.File{}, err
	}
	return file, nil
}

func UpdateFileStatus(ctx context.Context, fileId uuid.UUID, status string, fileSize int64, numChunks int) error {
	if fileId == uuid.Nil {
		return fmt.Errorf("Nil ID")
	}
	_, err := Db.ExecContext(ctx,
		`UPDATE yas.files SET status=$1, size=$2, num_chunks=$3 where ID=$4`,
		status, fileSize, numChunks, fileId)
	return err
}

func CheckFileExists(ctx context.Context, fileName string) (uuid.UUID, error) {
	res := uuid.Nil
	err := Db.QueryRowContext(ctx, 
		`SELECT id from yas.files WHERE name = ($1)`,
		fileName,
	).Scan(&res)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, nil
	}
	return res, err
}

func AddChunkRecords(ctx context.Context, chunkInfo *[]types.Chunk) error {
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

	_, err := Db.ExecContext(ctx,
		`DELETE FROM yas.chunks WHERE file_id = $1`,
	(*chunkInfo)[0].FileId)
	if err != nil {
		slog.Info("File records already exist, error while overwriting")
		return err
	} else {
		slog.Info("Successfully deleted older records")
	}

    query := `INSERT INTO yas.chunks (file_id, chunk_index, store_loc, chunk_size, checksum) VALUES ` +
        strings.Join(valueStrings, ", ")

    _, err = Db.ExecContext(ctx, query, valueArgs...)
    return err
}

func RetrieveChunkRecords(ctx context.Context, fileId uuid.UUID, chunkInfo *[]types.Chunk) error {
	if fileId == uuid.Nil {
		return fmt.Errorf("Nil UUID, Invalid")
	}
	rows, err := Db.QueryContext(ctx,
		`SELECT chunk_index, store_loc, chunk_size, checksum FROM yas.chunks WHERE file_id = ($1)`,
		fileId,
	)
	if errors.Is(err, sql.ErrNoRows) {
		slog.Info("No rows")
		return nil
	}
	if err != nil {
		return fmt.Errorf("Error while reading chunk information")
	}
	defer rows.Close()
	for rows.Next() {
		c := types.Chunk{FileId: fileId}
		err := rows.Scan(&c.ChunkIndex, &c.StoreLoc, &c.ChunkSize, &c.Checksum)
		if err != nil {
			return fmt.Errorf("Error while reading chunk information")
		}
		*chunkInfo = append(*chunkInfo, c)
	}
	return nil
}

