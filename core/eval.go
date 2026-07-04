package core

import (
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
	"time"
)

var RESP_NIL []byte = []byte("$-1\r\n")

func EvalAndRespond(cmd *RedisCmd, c io.ReadWriter) error {
	log.Println("command: ", cmd.Cmd)

	switch cmd.Cmd {
	case "PING":
		return evalPING(cmd.Args, c)
	case "SET":
		return evalSET(cmd.Args, c)
	case "GET":
		return evalGET(cmd.Args, c)
	case "TTL":
		return evalTTL(cmd.Args, c)
	case "DEL":
		return evalDELETE(cmd.Args, c)
	case "EXPIRE":
		return evalEXPIRE(cmd.Args, c)
	default:
		return evalUnknownCMD(cmd)
	}
}

func evalEXPIRE(args []string, c io.ReadWriter) error {
	if len(args) <= 1 {
		return errors.New("ERR wrong number of arguments for 'expire' command")
	}

	var key string = args[0]
	exDurationSec, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return errors.New("ERR value is not an integer or out of range")
	}

	obj := Get(key)

	// if key doesnt exist return 0 to client
	if obj == nil {
		c.Write(Encode(0, false))
		return nil
	}

	obj.ExpiresAt = time.Now().UnixMilli() + exDurationSec*1000
	c.Write(Encode(1, false))

	return nil
}

func evalDELETE(args []string, c io.ReadWriter) error {
	if len(args) == 0 {
		return errors.New("ERR wrong number of arguments for 'delete' command")
	}

	var deleteCount int64

	for _, key := range args {
		if ok := DELETE(key); ok {
			deleteCount++
		}
	}

	c.Write(Encode(deleteCount, false))

	return nil
}

func evalSET(args []string, c io.ReadWriter) error {
	if len(args) <= 1 {
		return errors.New("ERR wrong number of arguments for 'set' command")
	}

	var key, value string
	var expDurationMs int64 = -1

	key, value = args[0], args[1]

	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "EX", "ex":
			i++
			if i == len(args) {
				return errors.New("(error) ERR syntax error")
			}

			exDurationSec, err := strconv.ParseInt(args[3], 10, 64)

			if err != nil {
				return errors.New("ERR value is not an integer or out of range")
			}

			expDurationMs = exDurationSec * 1000
		default:
			return errors.New("ERR syntax error")
		}
	}

	Put(key, NewObj(value, expDurationMs))

	b := Encode("OK", true)

	c.Write(b)
	return nil
}

func evalGET(args []string, c io.ReadWriter) error {
	if len(args) != 1 {
		return errors.New("ERR wrong number of arguments for 'get' command")
	}

	var key string

	key = args[0]

	// get the key from hash table
	obj := Get(key)

	if obj == nil {
		c.Write(RESP_NIL)
		return nil
	}

	// if key has expired then return nil
	if obj.ExpiresAt != -1 && obj.ExpiresAt <= time.Now().UnixMilli() {
		c.Write(RESP_NIL)
		return nil
	}
	b := Encode(obj.Value, false)

	_, err := c.Write(b)

	return err
}

func evalTTL(args []string, c io.ReadWriter) error {
	if len(args) != 1 {
		return errors.New("ERR wrong number of arguments for 'ttl' command")
	}

	obj := Get(args[0])

	// if key doesnt exist
	if obj == nil {
		c.Write([]byte(":-2\r\n"))
		return nil
	}

	expiresAt := obj.ExpiresAt

	if expiresAt == -1 {
		c.Write([]byte(":-1\r\n"))
		return nil
	}
	if expiresAt == -2 {
		b := Encode(-2, false)
		c.Write(b)
		return nil
	}

	remainingTime := expiresAt - time.Now().UnixMilli()

	if remainingTime < 0 {
		c.Write([]byte(":-2\r\n"))
		return nil
	}

	c.Write(Encode(int64(remainingTime/1000), false))

	return nil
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
