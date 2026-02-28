package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"

	"github.com/gorilla/websocket"
)

var cmdCount atomic.Int64 // todo make every goroutine copy this value to themselves, to work with its version. But increment should stay atomic

const (
	targetDir = "../../testTemp"
)

func runCode(code []byte, conn *websocket.Conn, comm *runCommand) (*exec.Cmd, error) {
	writeFile(code, comm)

	var compileErr error
	if comm.isCompiled {
		compileErr = compile(conn, comm)
	}
	if compileErr != nil {
		return nil, compileErr
	}

	cmd, outPipe, stderr := run(comm)

	fmt.Println("Process ", cmd.Process.Pid, " started")

	go listenProcessOutput(outPipe, stderr, conn, cmd) // todo remove go

	return cmd, nil
}

func listenProcessOutput(outPipe io.ReadCloser, stderr *strings.Builder, conn *websocket.Conn, cmd *exec.Cmd) {
	outReader := bufio.NewReader(outPipe)
	var errOut error
	var bytesRead int
	bytesOut := make([]byte, 1024)

	for errOut == nil {
		bytesRead, errOut = outReader.Read(bytesOut)
		if len(strings.TrimSpace(stderr.String())) > 0 {
			errOutput := "ERR: " + stderr.String()
			conn.WriteMessage(1, []byte(errOutput))
			break
		}
		output := "OUT: " + string(bytesOut[:bytesRead])
		conn.WriteMessage(1, []byte(output))
	}
	cmd.Wait()
	fmt.Println("Cmd ", cmd.Process.Pid, " finished")

	delete(startedProcesses, cmd.Process.Pid)
}

func writeFile(code []byte, comm *runCommand) {
	filePath := targetDir + "/" + comm.file
	err := os.WriteFile(filePath, code, 0600)
	if err != nil {
		fmt.Println("Error writing file ", err.Error())
	}
}

func run(comm *runCommand) (cmd *exec.Cmd, outPipe io.ReadCloser, stderr *strings.Builder) {
	cmd = exec.Command(comm.runCommand, comm.runParts...)
	cmd.Dir = targetDir

	outPipe, _ = cmd.StdoutPipe()
	stderr = new(strings.Builder)
	cmd.Stderr = stderr
	cmd.Start()
	cmdCount.Add(1)

	return
}

func compile(conn *websocket.Conn, comm *runCommand) error {
	compileCmd := exec.Command(comm.compileCommand, comm.compileParts...)
	compileCmd.Dir = targetDir
	compileError := new(strings.Builder)
	compileCmd.Stderr = compileError
	compileCmd.Run()
	if len(strings.TrimSpace(compileError.String())) > 0 {
		errOutput := "ERR: " + compileError.String()
		conn.WriteMessage(1, []byte(errOutput))
		return errors.New("COMPILATION ERROR")
	}
	return nil
}

func killProcess(cmd *exec.Cmd) {
	cmd.Process.Kill()
	fmt.Println("Process ", cmd.Process.Pid, " killed")
}
