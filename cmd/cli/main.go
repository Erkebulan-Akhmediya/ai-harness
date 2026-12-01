package main

import (
	"bufio"
	"code/agents"
	"code/containers/providers/docker"
	"code/models/providers/openai"
	_ "embed"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

//go:embed system_prompt.txt
var sysPrompt string

func main() {
	checkEnv()

	signalChan := make(chan os.Signal, 10)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)

	container, err := docker.NewContainer()
	if err != nil {
		log.Fatalln("failed to create container:", err)
	}

	model := openai.NewModel()
	repoURL := os.Args[1]
	agentConfig := agents.AgentConfig{
		Model:     model,
		Container: container,
		RepoURL:   repoURL,
		SysPrompt: sysPrompt,
	}
	agent, err := agents.NewAgent(&agentConfig)
	if err != nil {
		log.Fatalln("failed to created an agent:", err)
	}
	defer agent.Close()

	done := make(chan bool)
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("user> ")
			if ok := scanner.Scan(); !ok {
				if err := scanner.Err(); err != nil {
					log.Println("failed to read input:", err)
					continue
				}
				break
			}
			task := scanner.Text()
			res, err := agent.DoTask(task)
			if err != nil {
				log.Println("failed to do task:", err)
				continue
			}
			fmt.Println("agent>", res)
		}
		done <- true
	}()

	select {
	case <-signalChan:
	case <-done:
	}
}

func checkEnv() {
	envVars := []string{"API_KEY", "MODEL", "GH_TOKEN"}
	for _, v := range envVars {
		if os.Getenv(v) == "" {
			log.Fatalln(v, "is not set")
		}
	}
}
