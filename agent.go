package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/julienschmidt/httprouter"
)

type Agent struct {
	checkHashes bool
	checkIntervalInSeconds int
	repository *Repository
	serverClient *UnixSocketClient
}

func newAgent(checkHashes bool) *Agent {
	return &Agent{
		checkHashes: checkHashes,
		repository: newRepository(),
		checkIntervalInSeconds: 5,
		serverClient: &UnixSocketClient{
			socketName: SERVER_SOCKET,
		},
	}
}

func (self *Agent) Start() {
	fmt.Println("starting monitoring")

	self.serverClient.Connect()
	go self.StartMonitoringServer()

	self.MonitorFiles()
}

func (self *Agent) StartMonitoringServer() {
	router := httprouter.New()

	router.GET("/files", self.getFiles)
	router.POST("/files", self.addFiles)
	router.DELETE("/files", self.removeFiles)

	server := http.Server {
		Handler: router,
	}

	os.Remove(AGENT_SOCKET)
	ln, err := net.Listen("unix", AGENT_SOCKET)
	if err != nil {
		panic(err)
	}

	server.Serve(ln)
}

func (self *Agent) getFiles(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	fmt.Println("get files called")

	files := self.repository.getFiles()

	bytes, err := json.Marshal(files)
	if err != nil {
		panic(err)
	}

	w.WriteHeader(200)
	w.Write(bytes)
}

func (self *Agent) addFiles(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	fmt.Println("add files called")

	var files []string
	err := json.NewDecoder(r.Body).Decode(&files)
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		fileInfo, err := getFileInfo(file, self.checkHashes)
		if err != nil {
			fmt.Printf("error getting file info for %s: %s\n", file, err)
			continue
		}

		self.repository.addFile(fileInfo)
	}

	w.WriteHeader(200)
}

func (self *Agent) removeFiles (w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	fmt.Println("remove files called")

	var files []string
	err := json.NewDecoder(r.Body).Decode(&files)
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		fileInfo, err := getFileInfo(file, self.checkHashes)
		if err != nil {
			fmt.Printf("error getting file info for %s: %s\n", file, err)
			continue
		}

		self.repository.removeFile(fileInfo.Path)
	}

	w.WriteHeader(200)
}

func (self *Agent) MonitorFiles() {
	self.updateFiles(self.repository.getFiles())

	for {
		changedFiles := []*FileInfo{}
		for _, fileInfo := range self.repository.getFiles() {
			fmt.Printf("checking file %s\n", fileInfo.Path)

			fileInfoFromDisk, err := getFileInfo(fileInfo.Path, self.checkHashes)
			if err != nil {
				fmt.Printf("error for file %s: %s\n", fileInfo.Path, err)
				continue
			}

			if fileInfo.lastModified != fileInfoFromDisk.lastModified {
				fmt.Printf("last modified time for file %s changed\n", fileInfo.Path)
			} else if fileInfo.size != fileInfoFromDisk.size {
				fmt.Printf("size for file %s changed\n", fileInfo.Path)
			} else if !bytes.Equal(fileInfo.Hash, fileInfoFromDisk.Hash) {
				fmt.Printf("hash for file %s changed\n", fileInfo.Path)
			} else {
				// no changes so just continue
				continue
			}

			changedFiles = append(changedFiles, fileInfoFromDisk)
		}

		self.updateFiles(changedFiles)
		time.Sleep(time.Duration(self.checkIntervalInSeconds) * time.Second)
	}
}

func (self *Agent) updateFiles(fileInfos []*FileInfo) {
	for _, fileInfo := range fileInfos {
		_, err := self.serverClient.sendRequest("sync", http.MethodPost, []string{fileInfo.Path})
		if err != nil {
			panic(err)
		}

		self.repository.updateFile(fileInfo)
	}
}