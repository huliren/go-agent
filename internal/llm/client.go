package llm

import "context"

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type Message struct {
	Role Role
	Text string
}

type GenerateRequest struct {
	Model        string
	Instructions string
	Messages     []Message
	Temperature  float64
	MaxTokens    int
}

type GenerateResponse struct {
	Message      Message
	Model        string
	FinishReason string
	Usage        TokenUsage
}

type TokenUsage struct {
	InputTokens  int
	OutputTokens int
	TotalTokens  int
}

type Client interface {
	Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
}
