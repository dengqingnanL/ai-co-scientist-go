package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// traceOn 由环境变量 COSCIENTIST_TRACE=1 打开，默认关闭，不影响正常运行。
var traceOn = os.Getenv("COSCIENTIST_TRACE") == "1"

var (
	traceMu      sync.Mutex
	llmCalls     []string
	dumpedPrompt = map[string]bool{}
)

// dumpPrompt 在 LLM 入口打印程序实际拼装的完整 prompt 原文。
// 用 system 全文作 key：完全相同只打一次，不同的 prompt（如六种 review）各打一次。
// COSCIENTIST_PROMPT=1 打开。
func dumpPrompt(system string, turns []Turn) {
	if os.Getenv("COSCIENTIST_PROMPT") != "1" {
		return
	}
	key := system + fmt.Sprintf("|turns=%d", len(turns))
	traceMu.Lock()
	defer traceMu.Unlock()
	if dumpedPrompt[key] {
		return
	}
	dumpedPrompt[key] = true
	fmt.Printf("\n===== AGENT PROMPT [%s] turns=%d =====\n", parseRole(system), len(turns))
	fmt.Printf("[SYSTEM]\n%s\n", system)
	for i, t := range turns {
		fmt.Printf("[TURN %d / %s]\n%s\n", i+1, t.Role, t.Content)
	}
	fmt.Println("===== END =====")
}

func parseRole(system string) string {
	for _, r := range []string{"GENERATION", "REFLECTION", "RANKING", "EVOLUTION", "METAREVIEW", "PROXIMITY"} {
		if strings.Contains(system, "ROLE:"+r) {
			return r
		}
	}
	return "UNKNOWN"
}

// stepf 打印执行流程的一个步骤（函数调用级），带锁保证并发输出不串行错乱。
func stepf(format string, args ...any) {
	if !traceOn {
		return
	}
	traceMu.Lock()
	defer traceMu.Unlock()
	fmt.Printf("[STEP] "+format+"\n", args...)
}

// recordLLMCall 记录一次真实的 LLM 调用，从 system 提示里解析 agent 角色。
func recordLLMCall(system string) {
	if !traceOn {
		return
	}
	role := parseRole(system)
	traceMu.Lock()
	llmCalls = append(llmCalls, role)
	fmt.Printf("[LLM #%03d] %s\n", len(llmCalls), role)
	traceMu.Unlock()
}

// dumpTraceSummary 打印 LLM 调用次数汇总 —— 执行流程的可核对证据。
func dumpTraceSummary() {
	if !traceOn {
		return
	}
	counts := map[string]int{}
	for _, r := range llmCalls {
		counts[r]++
	}
	fmt.Println("=== LLM 调用汇总（程序实际执行）===")
	fmt.Printf("总计 %d 次\n", len(llmCalls))
	for _, r := range []string{"GENERATION", "REFLECTION", "RANKING", "EVOLUTION", "METAREVIEW", "UNKNOWN"} {
		if counts[r] > 0 {
			fmt.Printf("  %-12s %d 次\n", r, counts[r])
		}
	}
}
