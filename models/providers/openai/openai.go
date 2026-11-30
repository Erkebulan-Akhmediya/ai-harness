package openai

import (
	"bytes"
	"code/models"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const (
	apiURL = "https://llm.alem.ai/v1/chat/completions"
)

var apiKey = os.Getenv("API_KEY")
var modelName = os.Getenv("MODEL")

func NewModel() models.Model {
	return &model{}
}

type model struct{}

func (a *model) Respond(messages []*models.Message, tools []*models.Tool) (*models.Response, error) {
	body, err := newRequestBody(messages, tools)
	if err != nil {
		return nil, fmt.Errorf("model: failed to construct request body: %s", err)
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("model: failed to stringify JSON: %s", err)
	}

	bodyReader := bytes.NewReader(bodyBytes)
	req, err := http.NewRequest(http.MethodPost, apiURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("model: failed to create request instance: %s", err)
	}
	req.Header.Add("Authorization", "Bearer "+apiKey)
	req.Header.Add("Content-Type", "application/json")
	httpRes, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("model: failed to send request: %s", err)
	}
	defer httpRes.Body.Close()
	if httpRes.StatusCode > 300 {
		return nil, fmt.Errorf("model: request failed with status: %s", httpRes.Status)
	}
	var modelRes response
	if err := json.NewDecoder(httpRes.Body).Decode(&modelRes); err != nil {
		return nil, fmt.Errorf("model: failed to parse response: %s", err)
	}
	resToolCalls := modelRes.Choices[0].Message.ToolCalls
	toolCalls := make([]*models.ToolCall, 0, len(resToolCalls))
	for _, resToolCall := range resToolCalls {
		args := make(map[string]any)
		json.Unmarshal([]byte(resToolCall.Function.Arguments), &args)
		toolCall := models.ToolCall{
			Id:       resToolCall.ID,
			ToolName: resToolCall.Function.Name,
			Args:     args,
		}
		toolCalls = append(toolCalls, &toolCall)
	}
	var finished bool
	finishReason := modelRes.Choices[0].FinishReason
	switch finishReason {
	case "stop":
		finished = true
	case "length":
		finished = true
	case "tool_calls":
		finished = false
	case "content_filter":
		// TODO: research this case, it may need improvements
		finished = true
	case "function_call":
		// TODO: research this case, it may need improvements
		finished = true
	default:
		return nil, fmt.Errorf("model: unknown finish reason: %s", finishReason)
	}
	res := models.Response{
		Text:      modelRes.Choices[0].Message.Content,
		ToolCalls: toolCalls,
		Finished:  finished,
	}
	return &res, nil
}

func newRequestBody(messages []*models.Message, tools []*models.Tool) (*requestBody, error) {
	msgList := newMessageList(messages)
	toolList, err := newToolList(tools)
	if err != nil {
		return nil, err
	}
	reqBody := requestBody{
		Model:      modelName,
		Messages:   msgList,
		Tools:      toolList,
		ToolChoice: "auto",
	}
	return &reqBody, nil
}

func newMessageList(messages []*models.Message) []*message {
	msgList := make([]*message, 0, len(messages))
	for _, msg := range messages {
		toolCalls := make([]*toolCall, 0, len(msg.ToolCalls))
		for _, msgToolCall := range msg.ToolCalls {
			tc := toolCall{
				Type: "function",
				ID:   msgToolCall.Id,
				Function: toolCallFunction{
					Name:      msgToolCall.ToolName,
					Arguments: msgToolCall.Args,
				},
			}
			toolCalls = append(toolCalls, &tc)
		}
		m := message{
			Role:       msg.Role,
			Content:    msg.Text,
			ToolCalls:  toolCalls,
			ToolCallID: msg.ToolCallId,
		}
		msgList = append(msgList, &m)
	}
	return msgList
}

type requestBody struct {
	Model      string     `json:"model"`
	Messages   []*message `json:"messages"`
	Tools      []*tool    `json:"tools"`
	ToolChoice string     `json:"tool_choice"` // values: auto/required/none
}

type message struct {
	Role       string      `json:"role"`
	Content    string      `json:"content"`
	ToolCalls  []*toolCall `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
}

type toolCall struct {
	ID       string           `json:"id"`
	Function toolCallFunction `json:"function"`
	Type     string           `json:"type"` // value always: "function"
}

type toolCallFunction struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type response struct {
	Choices []struct {
		Message struct {
			Content   string `json:"content"`
			ToolCalls []struct {
				ID       string `json:"id"`
				Function struct {
					Arguments string `json:"arguments"`
					Name      string `json:"name"`
				} `json:"function"`
			} `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"` // values: stop/length/tool_calls/content_filter/function_call
	} `json:"choices"`
}

func (a *model) Close() error {
	return nil
}
