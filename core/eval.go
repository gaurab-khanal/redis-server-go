package core

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
)

func EvalAndRespond(cmd *RedisCmd, c io.ReadWriter) error {
	log.Println("command: ", cmd.Cmd)

	switch cmd.Cmd {
	case "PING":
		return evalPING(cmd.Args, c)
	default:
		return evalUnknownCMD(cmd)
	}
}

func evalUnknownCMD(cmd *RedisCmd) error {
	var quoted string

	if len(cmd.Args) >= 1 {
		quoted = "'" + strings.Join(cmd.Args, "' '") + "'"
	}

	errMsg := fmt.Sprintf("ERR unknown command '%s', with args beginning with: %s", cmd.Cmd, quoted)

	return errors.New(errMsg)

}

func evalPING(args []string, c io.ReadWriter) error {
	var b []byte

	if len(args) >= 2 {
		return errors.New("ERR wrong number of arguments for 'ping' command")
	}

	if len(args) == 0 {
		b = Encode("PONG", true)
	} else {
		b = Encode(args[0], false)
	}

	_, err := c.Write(b)
	return err
}
