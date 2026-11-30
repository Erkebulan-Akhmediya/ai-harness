package main

import (
	"bufio"
	"code/agents"
	"code/containers/providers/docker"
	"code/models/providers/openai"
	"fmt"
	"log"
	"os"
)

var sysPrompt = `
your name is YerkeCode. you are a helpful coding agent.
you work on a project in a Debian docker container.
the current working directory is /app, it is also the directory where the project is located.
the directory is also a git repository.
the container has git and gh (github cli) installed. you can use GH_TOKEN (github token) environment variable to push changes.
`

func main() {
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
}
