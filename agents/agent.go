package agents

import (
	"code/containers"
	"code/models"
	"fmt"
)

type Agent interface {
	DoTask(task string) (string, error)
	Close() error
}

type AgentConfig struct {
	RepoURL   string
	Container containers.Container
	Model     models.Model
	SysPrompt string
}

func NewAgent(config *AgentConfig) (Agent, error) {
	a := agent{
		container: config.Container,
		model:     config.Model,
	}

	msg := models.Message{
		Role: "system",
		Text: config.SysPrompt,
	}
	a.messages = append(a.messages, &msg)

	if _, err := a.container.Exec("git", "clone", config.RepoURL, "/app"); err != nil {
		return nil, fmt.Errorf("agnet: failed to clone the repo: %s", err)
	}
	if _, err := a.container.Exec("cd", "/app"); err != nil {
		return nil, fmt.Errorf("agent: failed to cd into the repo dir: %s", err)
	}

	return &a, nil
}

type agent struct {
	container containers.Container
	model     models.Model
	messages  []*models.Message
}

func (a *agent) DoTask(task string) (string, error) {
	a.messages = append(a.messages, &models.Message{Role: "user", Text: task})

	for {
		res, err := a.model.Respond(a.messages, tools)
		if err != nil {
			return "", fmt.Errorf("agent: model failed to respond: %s", err)
		}
		message := models.Message{
			Role:      "assistant",
			Text:      res.Text,
			ToolCalls: res.ToolCalls,
		}
		a.messages = append(a.messages, &message)
		if res.Finished {
			return res.Text, nil
		}
		for _, toolCall := range res.ToolCalls {
			message := models.Message{
				Role:       "tool",
				ToolCallId: toolCall.Id,
			}
			res, err := a.handleToolCall(toolCall)
			if err != nil {
				message.Text = err.Error()
			}
			message.Text = res
			a.messages = append(a.messages, &message)
		}
	}
}

func (a *agent) Close() error {
	if err := a.container.Close(); err != nil {
		return fmt.Errorf("agent: failed to close agent container: %s", err)
	}
	return nil
}
