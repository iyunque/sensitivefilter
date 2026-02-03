package main

import (
	"fmt"
	"log"
	"math/rand"
	"time"

	"sensitivefilter/pkg/filter"
	"sensitivefilter/pkg/trie"
)

// 生成随机文本
func generateRandomText(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 .,!?"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[rand.Intn(len(charset))]
	}
	return string(result)
}

// 生成敏感词列表
func generateSensitiveWords(count int) []string {
	words := make([]string, count)
	for i := 0; i < count; i++ {
		// 生成2-8个字符的单词
		length := rand.Intn(7) + 2
		words[i] = generateRandomText(length)
	}
	return words
}

// 测试Trie树性能
func testTriePerformance(words []string, testText string) time.Duration {
	t := trie.NewSensitiveWordTrie()

	// 添加敏感词
	start := time.Now()
	for _, word := range words {
		t.AddWord(word, "test", "测试分类", 1)
	}
	addTime := time.Since(start)

	// 预热
	for i := 0; i < 100; i++ {
		t.Contains(testText)
	}

	// 测试查找性能
	start = time.Now()
	for i := 0; i < 1000; i++ {
		t.Contains(testText)
	}
	checkTime := time.Since(start)

	log.Printf("Trie树 - 添加%d个词耗时: %v, 1000次检查耗时: %v", len(words), addTime, checkTime)
	return checkTime
}

// 测试AC自动机性能
func testACAutomatonPerformance(words []string, testText string) time.Duration {
	ac := filter.NewACAutomaton()

	// 添加敏感词
	start := time.Now()
	for _, word := range words {
		ac.AddWord(word, "test", "测试分类", 1)
	}
	addTime := time.Since(start)

	// 预热
	for i := 0; i < 100; i++ {
		ac.Contains(testText)
	}

	// 测试查找性能
	start = time.Now()
	for i := 0; i < 1000; i++ {
		ac.Contains(testText)
	}
	checkTime := time.Since(start)

	log.Printf("AC自动机 - 添加%d个词耗时: %v, 1000次检查耗时: %v", len(words), addTime, checkTime)
	return checkTime
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// 测试不同规模的敏感词库
	wordCounts := []int{100, 500, 1000, 5000}
	testText := generateRandomText(1000) // 1KB测试文本

	fmt.Println("性能测试开始...")
	fmt.Println("测试文本长度:", len(testText), "字符")
	fmt.Println()

	for _, count := range wordCounts {
		fmt.Printf("=== 测试%d个敏感词 ===\n", count)

		// 生成敏感词
		words := generateSensitiveWords(count)

		// 确保测试文本包含一些敏感词
		if count > 0 {
			// 创建新的测试文本，避免修改影响后续测试
			newTestText := testText
			// 随机选择5个敏感词插入到测试文本中
			for i := 0; i < 5 && i < len(words); i++ {
				pos := rand.Intn(len(newTestText) - len(words[i]))
				newTestText = newTestText[:pos] + words[i] + newTestText[pos:]
			}
			testText = newTestText
		}

		// 测试Trie树
		trieTime := testTriePerformance(words, testText)

		// 测试AC自动机
		acTime := testACAutomatonPerformance(words, testText)

		// 计算性能提升
		improvement := float64(trieTime) / float64(acTime)
		fmt.Printf("性能对比: AC自动机比Trie树快%.2f倍\n", improvement)
		fmt.Println()

		// 验证结果一致性
		t := trie.NewSensitiveWordTrie()
		ac := filter.NewACAutomaton()

		for _, word := range words {
			t.AddWord(word, "test", "测试分类", 1)
			ac.AddWord(word, "test", "测试分类", 1)
		}

		trieContains := t.Contains(testText)
		acContains := ac.Contains(testText)

		if trieContains != acContains {
			log.Printf("警告: 结果不一致! Trie: %v, AC: %v", trieContains, acContains)
		} else {
			fmt.Println("结果验证: 一致 ✓")
		}

		fmt.Println()
	}

	fmt.Println("性能测试完成!")
}
