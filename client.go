package main

import (
	"fmt"
	"net/http"
)

func doClientCommand(args []string) {
	command := args[0]
	files := args[1:]

	var method string
	switch command {
	case "a":
		method = http.MethodPost
	case "d":
		method = http.MethodDelete
	case "g":
		method = http.MethodGet
	default:
		panic(fmt.Errorf("unknown command"))
	}

	client := &UnixSocketClient{
		socketName: AGENT_SOCKET,
	}
	client.Connect()

	responseBytes, err := client.sendRequest("files", method, files)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(responseBytes))
}
