package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/huliren/go-agent/internal/config"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if len(os.Args) > 1 {
		printCommand(cfg, strings.Join(os.Args[1:], " "))
		return
	}

	printWelcome(cfg)
}

func printWelcome(cfg config.Config) {
	fmt.Printf("应用: %s\n", cfg.AppName)
	fmt.Printf("版本: %s\n", cfg.Version)
	fmt.Printf("环境: %s\n", cfg.Env)
	fmt.Printf("默认模型: %s\n", cfg.Model)
	fmt.Println("第 1 天验收通过: CLI 已启动，配置已加载。")
}

func printCommand(cfg config.Config, input string) {
	fmt.Printf("应用: %s\n", cfg.AppName)
	fmt.Printf("收到输入: %s\n", input)
	fmt.Println("提示: 第 1 天只完成项目骨架，真实 LLM 调用会在第 3 天实现。")
}
