package core

import (
	"bytes"
	"errors"
	"io"
	"log"
	"strconv"
	"time"
)

var RESP_NIL []byte = []byte("$-1\r\n")
var RESP_OK []byte = []byte("+OK\r\n")
var RESP_ZERO []byte = []byte(":0\r\n")
var RESP_ONE []byte = []byte(":1\r\n")
var RESP_MINUS_1 []byte = []byte(":-1\r\n")
var RESP_MINUS_2 []byte = []byte(":-2\r\n")

func evalBGREWRITEAOF(args []string) []byte {
	DumpAllAOF()
	return RESP_OK
}

func EvalAndRespond(cmds RedisCmds, c io.ReadWriter) {
	log.Println("command: ", cmds)

	buf := EvalOnly(cmds)
	c.Write(buf)
}

// no response to client only evaluate command and execute it
func EvalOnly(cmds RedisCmds) []byte {
	var res []byte
	buf := bytes.NewBuffer(res)
	for _, cmd := range cmds {
		log.Println("command: ", cmd)
		switch cmd.Cmd {
		case "PING":
			buf.Write(evalPING(cmd.Args))
		case "SET":
			buf.Write(evalSET(cmd.Args))
			evalBGREWRITEAOF(cmd.Args)
		case "GET":
			buf.Write(evalGET(cmd.Args))
		case "TTL":
			buf.Write(evalTTL(cmd.Args))
		case "DEL":
			buf.Write(evalDELETE(cmd.Args))
		case "EXPIRE":
			buf.Write(evalEXPIRE(cmd.Args))
		case "INCR":
			buf.Write(evalINCR(cmd.Args))
		case "BGREWRITEAOF":
			buf.Write(evalBGREWRITEAOF(cmd.Args))
		default:
			buf.Write(Encode(errors.New("ERR wrong number of arguments for 'ping' command"), false))
		}

	}

	return buf.Bytes()
}

func evalINCR(args []string) []byte {
	if len(args) != 1 {
		return Encode(errors.New("ERR wrong number of arguments for 'incr' command"), false)
	}

	var key string = args[0]
	obj := Get(key)
	if obj == nil {
		obj = NewObj("0", -1, OBJ_TYPE_STRING, OBJ_ENCODING_INT)
		Put(key, obj)
	}

	if err := assertType(obj.TypeEncoding, OBJ_TYPE_STRING); err != nil {
		return Encode(err, false)
	}

	if err := assertEncoding(obj.TypeEncoding, OBJ_ENCODING_INT); err != nil {
		return Encode(err, false)
	}

	i, _ := strconv.ParseInt(obj.Value.(string), 10, 64)
	i++
	obj.Value = strconv.FormatInt(i, 10)

	return Encode(i, false)
}

func evalEXPIRE(args []string) []byte {
	if len(args) <= 1 {
		return Encode(errors.New("ERR wrong number of arguments for 'expire' command"), false)
	}

	var key string = args[0]
	exDurationSec, err := strconv.ParseInt(args[1], 10, 64)
	if err != nil {
		return Encode(errors.New("ERR value is not an integer or out of range"), false)
	}

	obj := Get(key)

	// if key doesnt exist return 0 to client
	if obj == nil {
		return (Encode(RESP_ZERO, false))
	}

	obj.ExpiresAt = time.Now().UnixMilli() + exDurationSec*1000
	return Encode(RESP_ONE, false)
}

func evalDELETE(args []string) []byte {
	if len(args) == 0 {
		return Encode(errors.New("ERR wrong number of arguments for 'delete' command"), false)
	}

	var deleteCount int64

	for _, key := range args {
		if ok := DELETE(key); ok {
			deleteCount++
		}
	}

	return Encode(deleteCount, false)
}

func evalSET(args []string) []byte {
	if len(args) <= 1 {
		return Encode(errors.New("ERR wrong number of arguments for 'set' command"), false)
	}

	var key, value string
	var expDurationMs int64 = -1

	key, value = args[0], args[1]
	oType, oEnc := deduceTypeEncoding(value)

	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "EX", "ex":
			i++
			if i == len(args) {
				return Encode(errors.New("(error) ERR syntax error"), false)
			}

			exDurationSec, err := strconv.ParseInt(args[3], 10, 64)

			if err != nil {
				return Encode(errors.New("ERR value is not an integer or out of range"), false)
			}

			expDurationMs = exDurationSec * 1000
		default:
			return Encode(errors.New("ERR syntax error"), false)
		}
	}

	Put(key, NewObj(value, expDurationMs, oType, oEnc))

	return Encode("OK", true)
}

func evalGET(args []string) []byte {
	if len(args) != 1 {
		return Encode(errors.New("ERR wrong number of arguments for 'get' command"), false)
	}

	var key string

	key = args[0]

	// get the key from hash table
	obj := Get(key)

	if obj == nil {
		return Encode(RESP_NIL, false)
	}

	// if key has expired then return nil
	if obj.ExpiresAt != -1 && obj.ExpiresAt <= time.Now().UnixMilli() {
		return Encode(RESP_NIL, false)
	}
	return Encode(obj.Value, false)

}

func evalTTL(args []string) []byte {
	if len(args) != 1 {
		return Encode(errors.New("ERR wrong number of arguments for 'ttl' command"), false)
	}

	obj := Get(args[0])

	// if key doesnt exist
	if obj == nil {
		return Encode(RESP_MINUS_2, false)
	}

	expiresAt := obj.ExpiresAt

	if expiresAt == -1 {
		return Encode(RESP_MINUS_1, false)
	}
	if expiresAt == -2 {
		return Encode(RESP_MINUS_2, false)
	}

	remainingTime := expiresAt - time.Now().UnixMilli()

	if remainingTime < 0 {
		return Encode(RESP_MINUS_2, false)
	}

	return Encode(int64(remainingTime/1000), false)
}

func evalPING(args []string) []byte {
	var b []byte

	if len(args) >= 2 {
		return Encode(errors.New("ERR wrong number of arguments for 'ping' command"), false)
	}

	if len(args) == 0 {
		b = Encode("PONG", true)
	} else {
		b = Encode(args[0], false)
	}

	return b
}
