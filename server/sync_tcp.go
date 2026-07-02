package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"strconv"
	"strings"

	"github.com/gaurab-khanal/redis-go/config"
	"github.com/gaurab-khanal/redis-go/core"
)

func RunSyncTCPServer() {
	log.Println("starting a synchronous TCP server on ", config.Host, config.Port)

	var con_clients int = 0

	// listening to configured host:port
	lsnr, err := net.Listen("tcp", config.Host+":"+strconv.Itoa(config.Port))

	if err != nil {
		panic(err)
	}
	fmt.Println("26adsdas")

	for {
		fmt.Println("asdasdasdasdasdad")
		// blocking call waiting for new client to connect
		c, err := lsnr.Accept()
		if err != nil {
			panic(err)
		}

		// incr num of concurrent clients
		con_clients += 1
		log.Println("client connected with address: ", c.RemoteAddr(), "concurrent clients", con_clients)

		for {
			// over the socket, continuously read the command and print it out
			cmd, err := readCommand(c)

			if err != nil {
				c.Close()
				con_clients -= 1
				log.Println("client disconneted", c.RemoteAddr(), "concurrent clients", con_clients)
				if err == io.EOF {
					break
				}
				log.Println("err", err)
				break
			}

			log.Println("command ", cmd)
			if err = respond(cmd, c); err != nil {
				log.Print("err write: ", err)
			}
		}
	}
}

func readCommand(c io.ReadWriter) (*core.RedisCmd, error) {
	// TODO: Max read in one shot is 512 bytes
	// To allow input > 512 bytes, then repeated read until
	// we get EOF or designated delimiter
	var buf []byte = make([]byte, 512)
	n, err := c.Read(buf[:])

	if err != nil {
		return nil, err
	}

	tokens, err := core.DecodeArrayString(buf[:n])

	if err != nil {
		return nil, err
	}
	return &core.RedisCmd{
		Cmd:  strings.ToUpper(tokens[0]),
		Args: tokens[1:],
	}, nil

}

func respond(cmd *core.RedisCmd, c io.ReadWriter) error {
	if err := core.EvalAndRespond(cmd, c); err != nil {
		respondError(err, c)
	}
	return nil
}

func respondError(err error, c io.ReadWriter) {
	c.Write([]byte(fmt.Sprintf("-%s\r\n", err)))
}
