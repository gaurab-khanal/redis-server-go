package core

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/gaurab-khanal/redis-go/config"
)

func dumpKey(fp *os.File, key string, obj *Obj) {
	cmd := fmt.Sprintf("SET %s %s", key, obj.Value)
	tokens := strings.Split(cmd, " ")
	fp.Write(Encode(tokens, false))
}

func DumpAllAOF() {
	fp, err := os.OpenFile(config.AOFFile, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Print("error", err)
		return
	}
	log.Println("rewriting AOF file at", config.AOFFile)
	for k, obj := range store {
		dumpKey(fp, k, obj)
	}
	log.Println("AOF file rewrite complete")
}

func ReadAOFFile() ([]byte, int, error) {
	fByte, err := os.ReadFile(config.AOFFile)
	n := len(fByte)

	if err != nil {
		fmt.Println(err)
		return nil, 0, err
	}

	return fByte, n, nil
}
