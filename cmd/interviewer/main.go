package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/lznauy/interviewer/internal/check"
	"github.com/lznauy/interviewer/internal/commit"
	"github.com/lznauy/interviewer/internal/dedup"
	"github.com/lznauy/interviewer/internal/detect"
	"github.com/lznauy/interviewer/internal/plan"
	"github.com/lznauy/interviewer/internal/review"
)

func usage() {
	fmt.Fprintln(os.Stderr, `Usage:
  interviewer detect [dir]         — 扫描子目录，查找已有面试记录
  interviewer check <dir>          — 校验 resume.json
  interviewer plan <dir>           — 计算出题指导 (新题)
  interviewer weights <dir>        — 查看所有 skill 的权重计算详情
  interviewer review <dir>         — 从错题随机取5道复习
  interviewer dedup <dir>          — 批量查重 (stdin: JSON string array)
  interviewer commit <dir>         — 落盘 (stdin: round result JSON)`)
	os.Exit(2)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	cmd := os.Args[1]

	// detect can run without a dir argument (default to ".")
	if cmd == "detect" {
		root := "."
		if len(os.Args) >= 3 {
			root = os.Args[2]
		}
		data, err := detect.RunAndFormat(root)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(data))
		return
	}

	if len(os.Args) < 3 {
		usage()
	}

	dir := os.Args[2]
	var output interface{}
	var err error

	switch cmd {
	case "check":
		output = check.Resume(dir)

	case "plan":
		output, err = plan.Run(dir)

	case "weights":
		output, err = plan.Weights(dir)

	case "review":
		output, err = review.Run(dir)

	case "dedup":
		output, err = runDedup(dir)

	case "commit":
		output, err = runCommit(dir)

	default:
		fmt.Fprintf(os.Stderr, "未知命令: %s\n", cmd)
		usage()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "序列化失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}

func runDedup(dir string) (interface{}, error) {
	var titles []string
	if err := json.NewDecoder(os.Stdin).Decode(&titles); err != nil {
		return nil, fmt.Errorf("解析 stdin 失败 (需要 JSON string array): %w", err)
	}
	return dedup.Run(dir, titles)
}

func runCommit(dir string) (interface{}, error) {
	var input commit.Input
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		return nil, fmt.Errorf("解析 stdin 失败 (需要 round result JSON): %w", err)
	}
	return commit.Run(dir, input)
}
