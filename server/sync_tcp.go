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
			cmds, err := readCommands(c)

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

			log.Println("command ", cmds)

			respond(cmds, c)
		}
	}
}

func readCommands(c io.ReadWriter) (core.RedisCmds, error) {
	// TODO: Max read in one shot is 512 bytes
	// To allow input > 512 bytes, then repeated read until
	// we get EOF or designated delimiter
	var buf []byte = make([]byte, 512)
	n, err := c.Read(buf[:])

	if err != nil {
		return nil, err
	}

	cmds, err := ByteToCmd(buf, n)

	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	return cmds, nil

}

func ByteToCmd(buf []byte, n int) (core.RedisCmds, error) {

	values, err := core.Decode(buf[:n])
	if err != nil {
		return nil, err
	}

	var cmds []*core.RedisCmd = make([]*core.RedisCmd, 0, len(values))

	for _, value := range values {

		tokens, err := toArrayString(value.([]interface{}))

		if err != nil {
			return nil, err
		}

		cmds = append(cmds, &core.RedisCmd{
			Cmd:  strings.ToUpper(tokens[0]),
			Args: tokens[1:],
		})
	}

	return cmds, nil
}

func toArrayString(ai []interface{}) ([]string, error) {
	as := make([]string, len(ai))
	for i := range ai {
		as[i] = ai[i].(string)
	}

	return as, nil

}

func respond(cmds core.RedisCmds, c io.ReadWriter) {
	core.EvalAndRespond(cmds, c)
}
