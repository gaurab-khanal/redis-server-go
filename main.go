package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/gaurab-khanal/redis-go/config"
	"github.com/gaurab-khanal/redis-go/server"
)

func setupFlags() {
	flag.StringVar(&config.Host, "host", "0.0.0.0", "host for redis server")
	flag.IntVar(&config.Port, "port", 7379, "port for redis server")
	flag.Parse()
}

func main() {
	setupFlags()
	log.Println("Server started...", "port", config.Port, "host", config.Host)
	err := server.RunAsyncTCPServer()
	fmt.Printf("22: ", err)
}
