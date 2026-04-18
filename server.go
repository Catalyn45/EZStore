package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/julienschmidt/httprouter"
)

type Server struct {
	host string
	port int
	adapter Adapter
}

func newServer(host string, port int) *Server {
	return &Server {
		host: host,
		port: port,
		adapter: &GoogleDriveAdapter{
			credentialsFileName: "./credentials.json",
		},
	}
}

func (self *Server) Start() {
	fmt.Println("starting server...")

	router := httprouter.New()

	router.POST("/sync", self.syncFiles)
	router.POST("/unsync", self.unsyncFiles)

	server := http.Server {
		Handler: router,
	}

	os.Remove(SERVER_SOCKET)
	ln, err := net.Listen("unix", SERVER_SOCKET)
	if err != nil {
		panic(err)
	}

	self.adapter.Initialize()
	server.Serve(ln)
}

func (self *Server) syncFiles(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	fmt.Println("sync file called")

	var files []string
	err := json.NewDecoder(r.Body).Decode(&files)
	if err != nil {
		panic(err)
	}

	var errors []string
	for _, file := range files {
		err := self.adapter.SyncFile(file)
		if err != nil {
			errors = append(errors, err.Error())
		}
	}

	if len(errors) == 0 {
		w.WriteHeader(200)
	} else {
		w.WriteHeader(400)
		b, err := json.Marshal(errors)
		if err != nil {
			panic(err)
		}

		w.Write(b)
	}
}

func (self *Server) unsyncFiles(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	fmt.Println("unsync file called")

	var files []string
	err := json.NewDecoder(r.Body).Decode(&files)
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		self.adapter.UnsyncFile(file)
	}

	w.WriteHeader(200)
}
