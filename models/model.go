package models

type Model interface {
	Respond(messages []*Message, tools []*Tool) (*Response, error)
}

type Message struct {
	Role       string // values: system/user/assistant/tool
	Text       string
	ToolCalls  []*ToolCall // for when assistant generates tool calls
	ToolCallId string      // for when a tool called
}

type Tool struct {
	Name        string
	Description string
	Args        []*Argument
}

type Argument struct {
	Name        string
	Description string
	Type        string               // values: string/number/boolean/array/object
	Items       *Argument            // specify when type is array (exlcude name prop)
	Fields      map[string]*Argument // specify when type is object (exclude name prop)
}

type Response struct {
	Text      string
	ToolCalls []*ToolCall
	Finished  bool
}

type ToolCall struct {
	Id       string
	ToolName string
	Args     map[string]any
}
