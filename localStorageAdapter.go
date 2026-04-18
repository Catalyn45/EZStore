package main

import (
	"io"
	"os"
	"path/filepath"
)

type LocalStorageAdapter struct {
	dataFolder string
}

func newLocalStorageAdapter(dataFolder string) *LocalStorageAdapter {
	return &LocalStorageAdapter{
		dataFolder: dataFolder,
	}
}

func (self *LocalStorageAdapter) Initialize() error {
	os.Mkdir(self.dataFolder, 0755)
	return nil
}

func (self *LocalStorageAdapter) SyncFile(path string) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()


	name := filepath.Base(path)
	tempFileName := name + ".tmp"

	out, err := os.Create(filepath.Join(self.dataFolder, tempFileName))
	if err != nil {
		return err
	}

	defer func() {
		cerr := out.Close()
		if err == nil {
			err = cerr
		}
	}()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	err = out.Sync()
	if err != nil {
		return err
	}

	// rename the file
	return os.Rename(filepath.Join(self.dataFolder, tempFileName), filepath.Join(self.dataFolder, name))
}

func (self *LocalStorageAdapter) UnsyncFile(path string) error {
	name := filepath.Base(path)
	return os.Remove(filepath.Join(self.dataFolder, name))
}
