package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"time"

	"golang.org/x/sys/unix"

	"github.com/gaurab-khanal/redis-go/config"
	"github.com/gaurab-khanal/redis-go/core"
)

var con_clients int = 0
var cronFrequency time.Duration = 1 * time.Second
var lastCronExecTime time.Time = time.Now()

func RunAsyncTCPServer() error {
	log.Println("starting an asynchronous TCP server on", config.Host, config.Port)
	max_clients := 2000000

	// create kqueue event objects to hold events
	var events []unix.Kevent_t = make([]unix.Kevent_t, max_clients)

	// create a socket
	serverFD, err := unix.Socket(unix.AF_INET, unix.SOCK_STREAM, 0)

	if err != nil {
		return err
	}

	// set the socket as non blocking
	err = unix.SetNonblock(serverFD, true)

	if err != nil {
		return err
	}

	defer unix.Close(serverFD)

	// bind ip and port
	ip4 := net.ParseIP(config.Host).To4()
	if ip4 == nil {
		return fmt.Errorf("invalid IPv4 address")
	}

	addr := &unix.SockaddrInet4{
		Port: config.Port,
	}
	copy(addr.Addr[:], ip4)
	if err = unix.Bind(serverFD, addr); err != nil {
		return err
	}

	// start listening
	if err = unix.Listen(serverFD, max_clients); err != nil {
		return err
	}

	// asyncIO starts here

	//create a kqueue instance
	kqueue, err := unix.Kqueue()
	if err != nil {
		log.Fatal(err)
	}
	defer unix.Close(kqueue)

	// now we need to associate the socket event to kqueue so that kqueue can notify when IO happens on socket
	changes := []unix.Kevent_t{
		{
			Ident:  uint64(serverFD),
			Filter: unix.EVFILT_READ,
			Flags:  unix.EV_ADD,
		},
	}

	// register the interest for kernal to watch for new socket connection
	_, err = unix.Kevent(kqueue, changes, nil, nil)

	if err != nil {
		log.Fatal(err)
	}

	for {
		// delete expired key with active method through 25% sampling
		// if 25% of the key is expired then check all expired key and delete it
		if time.Now().After(lastCronExecTime.Add(cronFrequency)) {
			core.DeleteExpiredKeys()
			lastCronExecTime = time.Now()
		}

		// see if any FD is ready for an IO
		nevents, err := unix.Kevent(kqueue, nil, events, nil)
		if err != nil {
			continue
		}

		for i := 0; i < nevents; i++ {
			// if the socket server itself is ready fer an IO
			if int(events[i].Ident) == serverFD {
				// accept incomming connection from a client
				clientFD, _, err := unix.Accept(serverFD)

				if err != nil {
					log.Println("err", err)
					continue
				}
				con_clients++
				if err := unix.SetNonblock(clientFD, true); err != nil {
					unix.Close(clientFD)
					continue
				}

				// watch new clientfd for read events
				changes := []unix.Kevent_t{
					{
						Ident:  uint64(clientFD),
						Filter: unix.EVFILT_READ,
						Flags:  unix.EV_ADD,
					},
				}

				// register the interest for kernal to watch for new read on server from client
				_, err = unix.Kevent(kqueue, changes, nil, nil)
				if err != nil {
					log.Println("err", err)
					continue
				}

				// execute AOF file commands
				fByte, n, err := core.ReadAOFFile()

				if err != nil {
					fmt.Println(err)
					continue
				}
				if n != 0 {

					cmds, _ := ByteToCmd(fByte, n)
					core.EvalOnly(cmds)
				}

			} else {
				// above if parts runs when clients want to connect with server for the 1st time
				// this else says client is sending the data to the server
				comm := core.FDComm{Fd: int(events[i].Ident)}
				cmds, err := readCommands(comm)

				if err != nil {
					// only close on real disconnects
					if err == unix.ECONNRESET || err == unix.EPIPE || err == io.EOF {
						unix.Close(int(events[i].Ident))
						con_clients--
					}
					continue
				}
				respond(cmds, comm)
			}
		}

	}
}
