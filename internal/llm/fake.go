package llm

import (
	"context"
	"errors"
)

type FakeClient struct {
	Response string
	Model    string
	Err      error
}

func (c FakeClient) Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if c.Err != nil {
		return nil, c.Err
	}

	if c.Response == "" {
		return nil, errors.New("fake client response is empty")
	}

	model := c.Model
	if model == "" {
		model = req.Model
	}

	outputTokens := len([]rune(c.Response))
	inputTokens := estimateInputTokens(req)

	return &GenerateResponse{
		Message: Message{
			Role: RoleAssistant,
			Text: c.Response,
		},
		Model:        model,
		FinishReason: "stop",
		Usage: TokenUsage{
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
			TotalTokens:  inputTokens + outputTokens,
		},
	}, nil
}

func estimateInputTokens(req GenerateRequest) int {
	total := len([]rune(req.Instructions))
	for _, msg := range req.Messages {
		total += len([]rune(msg.Text))
	}
	return total
}
