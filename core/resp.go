package core

import (
	"errors"
	"fmt"
)

func Decode(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, errors.New("no data")
	}

	value, _, err := DecodeOne(data)
	return value, err
}

// read a RESP encoded simple string from data and returns
// the string, the delta and the erorr
func DecodeOne(data []byte) (interface{}, int, error) {
	if len(data) == 0 {
		return nil, 0, errors.New("no data")
	}

	switch data[0] {
	case '+':
		return readSimpleStirng(data)
	case ':':
		return readInt64(data)
	case '$':
		return readBulkString(data)
	case '*':
		return readArray(data)
	case '-':
		return readError(data)
	default:
		return nil, 0, nil
	}
}

func readSimpleStirng(data []byte) (string, int, error) {
	// 1st chartacter +
	pos := 1

	for data[pos] != '\r' {
		pos++
	}

	return string(data[1:pos]), pos + 2, nil
}

func readInt64(data []byte) (int64, int, error) {
	// first character :
	pos := 1
	var value int64 = 0

	for data[pos] != '\r' {
		value = (value*10 + int64(data[pos]-'0'))
		pos++
	}
	return value, pos + 2, nil
}

func readBulkString(data []byte) (string, int, error) {
	// 1st string $
	pos := 1

	// reading the length and forwarding the pos by
	// the lenth of the integer + the first special character
	len, delta := readLength(data[pos:])
	pos += delta

	return string(data[pos:(pos + len)]), pos + len + 2, nil
}

// 1st int for length of string, and 2nd for tracking pos(pointer)
func readLength(data []byte) (int, int) {
	pos, leng := 0, 0

	for pos = range data {
		a := data[pos]
		if !(a >= '0' && a <= '9') {
			return leng, pos + 2
		}
		leng = leng*10 + int(a-'0')
	}

	return 0, 0
}
func readArray(data []byte) (interface{}, int, error) {
	// first character *
	pos := 1

	// read the length
	elementCount, delta := readLength(data[pos:])
	pos += delta
	var elements []interface{} = make([]interface{}, elementCount)

	for i := range elements {
		elem, delta, err := DecodeOne(data[pos:])
		if err != nil {
			return nil, 0, err
		}
		elements[i] = elem
		pos += delta
	}

	return elements, pos, nil
}

func readError(data []byte) (interface{}, int, error) {

	return readSimpleStirng(data)
}

func DecodeArrayString(data []byte) ([]string, error) {
	value, err := Decode(data)
	if err != nil {
		return nil, err
	}

	fmt.Println("dsfdsf: ", value)

	ts := value.([]interface{})
	tokens := make([]string, len(ts))

	for i := range tokens {
		tokens[i] = ts[i].(string)
	}

	return tokens, nil
}

func Encode(value interface{}, isSimple bool) []byte {
	switch v := value.(type) {
	case string:
		if isSimple {
			return []byte(fmt.Sprintf("+%s\r\n", v))
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))
	case int64, int, int16, int32:
		return []byte(fmt.Sprintf(":%d\r\n", v))
	}

	return []byte{}
}
