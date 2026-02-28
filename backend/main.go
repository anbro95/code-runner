package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("origin")
		fmt.Println("Connection origin: " + origin)
		return true
	},
}

type runCommand struct {
	isCompiled     bool
	compileCommand string
	compileParts   []string
	runCommand     string
	runParts       []string
	file           string
}

var connectionId = 0
var startedProcesses = make(map[int]*exec.Cmd) // todo sync.Map

func handler(w http.ResponseWriter, r *http.Request) {
	connectionId++
	fmt.Println("Connection ", connectionId, " started")
	lang := r.URL.Query().Get("lang")

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error : ", err)
		return
	}
	processMessage(conn, lang)
}

func processMessage(conn *websocket.Conn, lang string) {
	var cmd *exec.Cmd
	for {
		_, message, err := conn.ReadMessage()
		if err != nil { // connection closed
			if cmd != nil {
				cmd.Process.Kill()
				delete(startedProcesses, cmd.Process.Pid)
			}
			fmt.Println("Connection", connectionId, " probably closed")
			return
		}

		// got message
		if cmd != nil { // stop previous process of the same connection
			killProcess(cmd)
			delete(startedProcesses, cmd.Process.Pid)
		}

		var newCmd *exec.Cmd
		var runErr error

		comm, ok := langCommands[lang]
		if !ok {
			// todo move to connection start
			conn.WriteMessage(1, []byte("Chosen lang is not supported yet"))
			conn.Close()
			return
		}
		newCmd, runErr = runCode(message, conn, comm)

		if runErr == nil {
			cmd = newCmd
			startedProcesses[cmd.Process.Pid] = cmd
		}
	}
}

func main() {

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		for sig := range c {
			if sig == syscall.SIGINT || sig == syscall.SIGTERM {
				fmt.Println("\nServer received signal ", sig, ", closing ...")
				cleanup()
				os.Exit(0)
			}
		}
	}()

	http.HandleFunc("/echo", handler)
	http.ListenAndServe(":12345", nil)
}

func cleanup() {
	fmt.Println("Cleanup started, ", len(startedProcesses), " processes to be killed")
	for _, process := range startedProcesses {
		killProcess(process)
	}
	fmt.Println("\nCleanup finished, shutting down ...")
}
