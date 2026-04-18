package main

import (
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
)

const (
	AGENT_SOCKET = "agent.sock"
	SERVER_SOCKET = "server.sock"
)

func getFileInfo(file string, includeHash bool) (*FileInfo, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}

	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	size := info.Size()
	lastModified := info.ModTime().String()


	var hashSum []byte
	if includeHash {
		h := sha256.New()
		_, err = io.Copy(h, f)
		if err != nil {
			return nil, err
		}

		hashSum = h.Sum(nil)
	}

	return &FileInfo{
		Path:         file,
		size:         size,
		lastModified: lastModified,
		Hash:         hashSum,
	}, nil
}

func jsonFromFile(file string, obj any) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}

	defer f.Close()

	return json.NewDecoder(f).Decode(obj)
}
