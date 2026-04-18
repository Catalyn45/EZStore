package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
)

type UnixSocketClient struct {
	client *http.Client
	socketName string
}

func (self *UnixSocketClient) Connect() {
	tr := &http.Transport{
		Dial: self.unixSockDial,
	}

	self.client = &http.Client{Transport: tr}
}

func (self *UnixSocketClient) unixSockDial(proto, addr string) (conn net.Conn, err error) {
    return net.Dial("unix", self.socketName)
}

func (self *UnixSocketClient) sendRequest(route string, method string, body any) ([]byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}

	base, _ := url.Parse("http://dummy/")
	rel, _ := url.Parse(route)

	full := base.ResolveReference(rel)

	req, err := http.NewRequest(method, full.String(), bytes.NewReader(b))
	if err != nil {
		panic(err)
	}

	resp, err := self.client.Do(req)
	if err != nil {
		panic(err)
	}

	defer resp.Body.Close()

	responseBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("server request error: %s", string(responseBody))
	}

	return responseBody, nil
}
