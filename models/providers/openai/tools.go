package openai

import (
	"code/models"
	"fmt"
)

type tool struct {
	Type     string   `json:"type"`
	Function function `json:"function"`
}

type function struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Parameters  parameters `json:"parameters"`
}

type parameters struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Required   []string       `json:"required"`
}

func newToolList(tools []*models.Tool) ([]*tool, error) {
	reqTools := make([]*tool, 0, len(tools))
	for _, t := range tools {
		reqToolArgs, err := newToolArgs(t)
		if err != nil {
			return nil, err
		}
		reqTool := newTool(t, reqToolArgs)
		reqTools = append(reqTools, reqTool)
	}
	return reqTools, nil
}

func newTool(t *models.Tool, args map[string]any) *tool {
	return &tool{
		Type: "function", // type is always function
		Function: function{
			Name:        t.Name,
			Description: t.Description,
			Parameters: parameters{
				Type:       "object", // type is always object
				Properties: args,
				Required:   []string{},
			},
		},
	}
}

func newToolArgs(tool *models.Tool) (map[string]any, error) {
	reqArgs := make(map[string]any, len(tool.Args))
	for _, arg := range tool.Args {
		reqArg := make(map[string]any)
		reqArg["type"] = arg.Type
		reqArg["description"] = arg.Description
		switch arg.Type {
		case "string":
		case "number":
		case "boolean":
		case "array":
			items := make(map[string]any)
			items["type"] = arg.Items.Type
			reqArg["items"] = items
		case "object":
			properties := make(map[string]map[string]any, len(arg.Fields))
			for name, field := range arg.Fields {
				properties[name]["type"] = field.Type
			}
			reqArg["properties"] = properties
		default:
			return nil, fmt.Errorf("invalid tool argument type: %s", arg.Type)
		}
		reqArgs[arg.Name] = reqArg
	}
	return reqArgs, nil
}
