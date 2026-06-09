package dbops 

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"fmt"
	"strings"
	"github.com/google/uuid"
	"yas3/types"
)

var Db *sql.DB

func InitializeBucket(ctx context.Context, bucketName string) (error) {
	_, err := Db.ExecContext(ctx,
		`INSERT INTO yas.buckets (name) VALUES ($1) ON CONFLICT (name) DO NOTHING`,
		bucketName,
	)
	return err
}

func CheckBucketExists(ctx context.Context, bucketName string) (bool, error) {
	slog.Info("Checking if bucket exists", "bucket", bucketName)
	var name string
	err := Db.QueryRowContext(ctx,
		`SELECT name FROM yas.buckets WHERE (name) = ($1)`,
		bucketName,
	).Scan(&name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		} else {
			return false, err
		}
	}
	return true, nil
}

func GetBuckets(ctx context.Context) ([]types.Bucket, error) {
	var buckets []types.Bucket
	rows, err := Db.QueryContext(ctx,
		`SELECT name, created_at FROM yas.buckets`,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return buckets, nil
		}
		return buckets, err
	}
	defer rows.Close()
	for rows.Next() {
		bucket := types.Bucket{}
		err = rows.Scan(&bucket.Name, &bucket.CreationDate)
		if err != nil { return buckets, err }
		buckets = append(buckets, bucket)
	}
	return buckets, nil
}

func ListObjects(ctx context.Context, bucketName string) ([]types.File, error) {
	var files []types.File
	rows, err := Db.QueryContext(ctx,
		`SELECT id, name, size, num_chunks, status, created_at FROM yas.files WHERE bucket_name = ($1)`,
		bucketName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return files, nil
		}
		return files, err
	}
	defer rows.Close()
	for rows.Next() {
		file := types.File{}
		err = rows.Scan(&file.FileId,&file.Name, &file.Size, &file.NumChunks, &file.Status, &file.CreatedAt)
		if err != nil { return files, err }
		files = append(files, file)
	}
	return files, nil
}


func ListObjectsWithPrefix(ctx context.Context, bucketName string, prefix string) ([]types.File, error) {
	var files []types.File
	rows, err := Db.QueryContext(ctx,
		`SELECT id, name, size, num_chunks, status, created_at FROM yas.files
		 WHERE bucket_name = ($1) AND name LIKE ($2) || '%'
		 ORDER BY name
		 `,
		bucketName, prefix,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return files, nil
		}
		return files, err
	}
	defer rows.Close()
	for rows.Next() {
		file := types.File{}
		err = rows.Scan(&file.FileId,&file.Name, &file.Size, &file.NumChunks, &file.Status, &file.CreatedAt)
		if err != nil { return files, err }
		files = append(files, file)
	}
	return files, nil

}
func InitializeObject(ctx context.Context, bucketName string, objectName string) (types.File, error) {
	var file types.File
	bucketExists, err := CheckBucketExists(ctx, bucketName)
	if err != nil {
		return file, err
	}
	if !bucketExists {
		if err := InitializeBucket(ctx, bucketName); err != nil {return file, err}
	}
    err = Db.QueryRowContext(ctx,
        `INSERT INTO yas.files (name, bucket_name) VALUES ($1, $2) RETURNING id, name, size, num_chunks, status, created_at`,
        objectName, bucketName,
    ).Scan(&file.FileId, &file.Name, &file.Size, &file.NumChunks, &file.Status, &file.CreatedAt)
    if err != nil {
        return types.File{}, err
    }
    return file, nil
}

func GetObjectStatus(ctx context.Context, bucketName string, objectName string) (types.File, error) {
	if objectName == "" {
		return types.File{}, fmt.Errorf("Empty string, invalid")
	}
	slog.Info("Checking for object", "bucket", bucketName, "object", objectName)
	var file types.File
	err := Db.QueryRowContext(ctx,
		`SELECT id, name, size, num_chunks, status, created_at FROM yas.files WHERE name = ($1) AND bucket_name = ($2) LIMIT 1`,
		objectName, bucketName,
	).Scan(&file.FileId, &file.Name, &file.Size, &file.NumChunks, &file.Status, &file.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return types.File{}, nil
		}
		return types.File{}, err
	}
	return file, nil
}

func UpdateObjectStatus(ctx context.Context, fileId uuid.UUID, status string, fileSize int64, numChunks int) error {
	if fileId == uuid.Nil {
		return fmt.Errorf("Nil ID")
	}
	_, err := Db.ExecContext(ctx,
		`UPDATE yas.files SET status=$1, size=$2, num_chunks=$3 where ID=$4`,
		status, fileSize, numChunks, fileId)
	return err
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

