package llm

import (
	"context"
	"errors"
	"testing"
)

func TestFakeClientGenerate(t *testing.T) {
	client := FakeClient{
		Response: "测试",
		Model:    "fake-model",
	}

	resp, err := client.Generate(context.Background(), GenerateRequest{
		Model:        "default-model",
		Instructions: "你是测试助手",
		Messages: []Message{
			{Role: RoleUser, Text: "hello"},
		},
	})

	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if resp.Message.Role != RoleAssistant {
		t.Fatalf("期望角色为 assistant，实际为 %s", resp.Message.Role)
	}

	if resp.Message.Text != "测试" {
		t.Fatalf("期望回答不匹配: %s", resp.Message.Text)
	}

	if resp.Model != "fake-model" {
		t.Fatalf("期望模型为 fake-model，实际为 %s", resp.Model)
	}

	if resp.Usage.TotalTokens <= 0 {
		t.Fatalf("期望 token 用量大于 0，实际为 %d", resp.Usage.TotalTokens)
	}
}

func TestFakeClientResponseIsEmpty(t *testing.T) {
	client := FakeClient{
		Response: "",
	}

	_, err := client.Generate(context.Background(), GenerateRequest{
		Model:        "default-model",
		Instructions: "你是测试助手",
		Messages: []Message{
			{Role: RoleUser, Text: "hello"},
		},
	})

	if err == nil {
		t.Fatalf("返回消息为空！！！")
	}
}

func TestFakeClientRespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := FakeClient{Response: "不会返回"}
	_, err := client.Generate(ctx, GenerateRequest{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("期望 context.Canceled，实际为 %v", err)
	}
}
