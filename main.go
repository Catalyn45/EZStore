package main

import (
	"fmt"
	"flag"
)

const (
	MODE_CLIENT = "client"
	MODE_AGENT = "agent"
	MODE_SERVER = "server"
)

func main() {
	mode := flag.String("mode", MODE_AGENT, "can be one of \"client\", \"agent\" or \"server\"")
	host := flag.String("host", "127.0.0.1", "the host for the server to run")
	port := flag.Int("port", 3000, "port for the server in order to run")
	flag.Parse()

	if *mode == MODE_CLIENT {
		files := flag.Args()
		doClientCommand(files)
		return;
	}

	if *mode == MODE_AGENT {
		agent := newAgent(false)
		agent.Start()
		return
	}

	if *mode == MODE_SERVER {
		server := newServer(*host, *port)
		server.Start()
		return
	}

	panic(fmt.Errorf("unrecognized mode: \"%s\"", *mode))

}