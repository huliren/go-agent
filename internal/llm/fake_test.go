package llm

import (
	"context"
	"errors"
	"testing"
)

func TestFakeClientGenerate(t *testing.T) {
	client := FakeClient{
		Response: "这是一个测试回答",
		Model:    "fake-model",
	}

	resp, err := client.Generate(context.Background(), GenerateRequest{
		Model:        "default-model",
		Instructions: "你是一个测试助手",
		Messages: []Message{
			{Role: RoleUser, Text: "你好"},
		},
	})
	if err != nil {
		t.Fatalf("Generate 返回错误: %v", err)
	}

	if resp.Message.Role != RoleAssistant {
		t.Fatalf("期望角色为 assistant，实际为 %s", resp.Message.Role)
	}

	if resp.Message.Text != "这是一个测试回答" {
		t.Fatalf("期望回答不匹配: %s", resp.Message.Text)
	}

	if resp.Model != "fake-model" {
		t.Fatalf("期望模型为 fake-model，实际为 %s", resp.Model)
	}

	if resp.Usage.TotalTokens <= 0 {
		t.Fatalf("期望 token 用量大于 0，实际为 %d", resp.Usage.TotalTokens)
	}
}

func TestFakeClientUsesRequestModelWhenModelIsEmpty(t *testing.T) {
	client := FakeClient{Response: "ok"}

	resp, err := client.Generate(context.Background(), GenerateRequest{
		Model: "request-model",
	})
	if err != nil {
		t.Fatalf("Generate 返回错误: %v", err)
	}

	if resp.Model != "request-model" {
		t.Fatalf("期望使用请求模型，实际为 %s", resp.Model)
	}
}

func TestFakeClientReturnsConfiguredError(t *testing.T) {
	expectedErr := errors.New("模型失败")
	client := FakeClient{
		Response: "不会返回",
		Err:      expectedErr,
	}

	_, err := client.Generate(context.Background(), GenerateRequest{})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("期望错误 %v，实际为 %v", expectedErr, err)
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
