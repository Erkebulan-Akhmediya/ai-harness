package agents

import (
	"code/models"
	"fmt"
	"log"
)

var tools = []*models.Tool{
	{
		Name:        "tree",
		Description: "shows a direrctory structure in a form of tree (similar to tree command on Linux)",
		Args:        nil,
	},
	{
		Name:        "shell",
		Description: "executes a command in shell",
		Args: []*models.Argument{
			{
				Name:        "command",
				Description: "shell command name (for example: \"ls\")",
				Type:        "string",
			},
			{
				Name:        "args",
				Description: "arguments to the shell command (for exmaple: [\"-la\"])",
				Type:        "array",
				Items: &models.Argument{
					Type: "string",
				},
			},
		},
	},
}

func (a *agent) handleToolCall(toolCall *models.ToolCall) (string, error) {
	log.Println("agent: calling a tool:", toolCall.ToolName, toolCall.Args)

	toolFn := toolFuncs[toolCall.ToolName]
	if toolFn == nil {
		return "", fmt.Errorf("unknown tool: %s", toolCall.ToolName)
	}

	res, err := toolFn(a, toolCall.Args)
	if err != nil {
		return "", fmt.Errorf("tool call with ID %s failed: %s", toolCall.Id, err)
	}
	return res, nil
}

var toolFuncs = map[string]tool{
	"tree":  tree,
	"shell": shell,
}

type tool func(a *agent, args map[string]any) (string, error)

func tree(a *agent, args map[string]any) (string, error) {
	return a.container.Exec("tree")
}

func shell(a *agent, args map[string]any) (string, error) {
	command, ok := args["command"].(string)
	if !ok {
		return "", fmt.Errorf("failed to call a tool: shell")
	}
	rawCmdArgs, ok := args["args"].([]any)
	if !ok {
		return "", fmt.Errorf("failed to call a tool: shell")
	}
	cmdArgs := make([]string, 0, len(rawCmdArgs))
	for _, rawArg := range rawCmdArgs {
		cmdArg, ok := rawArg.(string)
		if !ok {
			return "", fmt.Errorf("failed to call a tool: shell, with args: %v", rawCmdArgs)
		}
		cmdArgs = append(cmdArgs, cmdArg)
	}
	return a.container.Exec(command, cmdArgs...)
}
