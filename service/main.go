package main

import (
	"fmt"
	cli "service-rpc/service/gen/export_wasi_cli_run"
	_ "service-rpc/service/gen/wit_exports"

	"github.com/jamesstocktonj1/componentize-sdk/net/socket"
	_ "github.com/jamesstocktonj1/componentize-sdk/net/wasihttp"
)

func init() {
	cli.SetRun(run)
}

func run() error {
	listener, err := socket.Listen("tcp", "0.0.0.0:8040")
	if err != nil {
		return err
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}

		go func() {
			fmt.Fprintln(conn, "Hello, Socket!")
			defer conn.Close()
		}()
	}
}

func main() {}
