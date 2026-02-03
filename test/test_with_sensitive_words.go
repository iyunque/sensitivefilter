package main

import (
	"fmt"
	"time"

	"sensitivefilter/pkg/filter"
	"sensitivefilter/pkg/trie"
)

func main() {
	fmt.Println("测试包含敏感词的性能...")

	// 测试用例
	testCases := []struct {
		name  string
		count int
	}{
		{"100个词", 100},
		{"500个词", 500},
		{"1000个词", 1000},
	}

	for _, tc := range testCases {
		fmt.Printf("\n=== 测试: %s ===\n", tc.name)

		// 生成测试数据
		words := generateWords(tc.count)

		// 创建包含敏感词的测试文本
		testText := "这是一个测试文本"
		for i := 0; i < 10 && i < len(words); i++ {
			testText += " " + words[i]
		}
		testText += " 这是文本的结尾部分。"

		fmt.Printf("测试文本长度: %d 字符\n", len([]rune(testText)))
		fmt.Printf("测试文本: %s\n", testText)

		// 测试Trie树
		t := trie.NewSensitiveWordTrie()
		start := time.Now()
		for _, word := range words {
			t.AddWord(word, "test", "测试分类", 1)
		}
		trieAddTime := time.Since(start)

		// 预热
		for i := 0; i < 100; i++ {
			t.Contains(testText)
		}

		// 测量检查时间
		iterations := 1000
		start = time.Now()
		for i := 0; i < iterations; i++ {
			t.Contains(testText)
		}
		trieCheckTime := time.Since(start)

		// 测试AC自动机
		ac := filter.NewACAutomaton()
		start = time.Now()
		for _, word := range words {
			ac.AddWord(word, "test", "测试分类", 1)
		}
		acAddTime := time.Since(start)

		// 预热
		for i := 0; i < 100; i++ {
			ac.Contains(testText)
		}

		// 测量检查时间
		start = time.Now()
		for i := 0; i < iterations; i++ {
			ac.Contains(testText)
		}
		acCheckTime := time.Since(start)

		// 验证结果
		trieResult := t.Contains(testText)
		acResult := ac.Contains(testText)

		// 输出结果
		fmt.Printf("\nTrie树:\n")
		fmt.Printf("  添加时间: %v\n", trieAddTime)
		fmt.Printf("  1000次检查时间: %v\n", trieCheckTime)
		fmt.Printf("  平均检查时间: %v\n", trieCheckTime/time.Duration(iterations))
		fmt.Printf("  结果: %v\n", trieResult)

		fmt.Printf("\nAC自动机:\n")
		fmt.Printf("  添加时间: %v\n", acAddTime)
		fmt.Printf("  1000次检查时间: %v\n", acCheckTime)
		fmt.Printf("  平均检查时间: %v\n", acCheckTime/time.Duration(iterations))
		fmt.Printf("  结果: %v\n", acResult)

		// 性能对比
		if trieResult == acResult {
			fmt.Printf("\n结果验证: 一致 ✓\n")

			// 计算性能提升
			if acCheckTime < trieCheckTime {
				speedup := float64(trieCheckTime) / float64(acCheckTime)
				fmt.Printf("性能提升: AC自动机比Trie树快%.2f倍\n", speedup)
			} else {
				speedup := float64(acCheckTime) / float64(trieCheckTime)
				fmt.Printf("性能对比: Trie树比AC自动机快%.2f倍\n", speedup)
			}
		} else {
			fmt.Printf("\n警告: 结果不一致! Trie: %v, AC: %v\n", trieResult, acResult)
		}

		// 详细匹配信息
		trieMatches := t.Search(testText)
		acMatches := ac.Search(testText)

		fmt.Printf("\n匹配详情:\n")
		fmt.Printf("  Trie树匹配数: %d\n", len(trieMatches))
		fmt.Printf("  AC自动机匹配数: %d\n", len(acMatches))

		if len(trieMatches) > 0 {
			fmt.Printf("  Trie树匹配示例: %v\n", trieMatches[0])
		}
		if len(acMatches) > 0 {
			fmt.Printf("  AC自动机匹配示例: %v\n", acMatches[0])
		}
	}

	fmt.Println("\n测试完成!")
}

func generateWords(count int) []string {
	words := make([]string, count)
	for i := 0; i < count; i++ {
		words[i] = fmt.Sprintf("敏感词%d", i)
	}
	return words
}
