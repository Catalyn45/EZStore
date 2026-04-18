package main

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

type Repository struct {
	dbName string
	db     *sql.DB
}

func newRepository() *Repository {
	db, err := sql.Open("sqlite3", "./foo.db")
	if err != nil {
		panic(err)
	}

	createTableStmt := `
		CREATE TABLE IF NOT EXISTS files (
			id INTEGER PRIMARY KEY,
			path TEXT NOT NULL UNIQUE,
			size INTEGER NOT NULL,
			lastModified TEXT,
			hash BLOB32
		);
	`

	_, err = db.Exec(createTableStmt)
	if err != nil {
		panic(err)
	}

	return &Repository{
		dbName: "foo.db",
		db:     db,
	}
}

type FileInfo struct {
	Path string
	size int64
	lastModified string
	Hash []byte
}

func (this *Repository) getFiles() []*FileInfo {
	getFilesStmt := `
		SELECT path, size, lastModified, hash from files;
	`

	row, err := this.db.Query(getFilesStmt);
	if err != nil {
		panic(err)
	}

	defer row.Close()

	var fileInfos []*FileInfo
	for row.Next() {
		var path string
		var size int64
		var lastModified string
		var hash []byte

		err := row.Scan(&path, &size, &lastModified, &hash)
		if err != nil {
			panic(err)
		}
		
		fileInfos = append(fileInfos, &FileInfo{
			Path: path,
			size: size,
			lastModified: lastModified,
			Hash: hash,
		})
	}

	return fileInfos
}

func (this *Repository) addFile(fileInfo *FileInfo) {
	insertFileStmt := `
		INSERT INTO files (path, size, lastModified, hash) VALUES (?, ?, ?, ?);
	`

	preparedStmt, err := this.db.Prepare(insertFileStmt)
	if err != nil {
		panic(err)
	}

	_, err = preparedStmt.Exec(fileInfo.Path, fileInfo.size, fileInfo.lastModified, fileInfo.Hash)
	if err != nil {
		panic(err)
	}
}

func (this *Repository) removeFile(file string) {
	deleteFileStmt := `
		DELETE FROM files WHERE path == ?;
	`

	preparedStmt, err := this.db.Prepare(deleteFileStmt)
	if err != nil {
		panic(err)
	}

	_, err = preparedStmt.Exec(file)
	if err != nil {
		panic(err)
	}
}

func (this *Repository) updateFile(fileInfo *FileInfo) {
	updateFileStmt := `
		UPDATE files
		SET
			size = ?,
			lastModified = ?,
			hash = ?
		WHERE path = ?;
	`

	preparedStmt, err := this.db.Prepare(updateFileStmt)
	if err != nil {
		panic(err)
	}

	_, err = preparedStmt.Exec(fileInfo.size, fileInfo.lastModified, fileInfo.Hash, fileInfo.Path)
	if err != nil {
		panic(err)
	}
}
