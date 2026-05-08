package core

type RedisCmd struct {
	Cmd  string
	Args []string
}

// +4\r\nPING\r\n
