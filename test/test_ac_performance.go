package main

import (
	"fmt"
	"log"
	"time"

	"sensitivefilter/pkg/filter"
)

func main() {
	fmt.Println("AC自动机性能分析...")
	
	// 测试不同大小的敏感词库
	testCases := []struct {
		name  string
		count int
	}{
		{"100个词", 100},
		{"500个词", 500},
		{"1000个词", 1000},
		{"5000个词", 5000},
	}
	
	for _, tc := range testCases {
		fmt.Printf("\n=== 测试: %s ===\n", tc.name)
		
		// 生成测试数据
		words := generateWords(tc.count)
		testText := generateText(1000)
		
		// 测试AC自动机
		ac := filter.NewACAutomaton()
		
		// 测量添加时间
		start := time.Now()
		for _, word := range words {
			ac.AddWord(word, "test", "测试分类", 1)
		}
		addTime := time.Since(start)
		
		// 预热
		for i := 0; i < 100; i++ {
			ac.Contains(testText)
		}
		
		// 测量检查时间
		iterations := 1000
		start = time.Now()
		for i := 0; i < iterations; i++ {
			ac.Contains(testText)
		}
		checkTime := time.Since(start)
		
		// 计算平均时间
		avgCheckTime := checkTime / time.Duration(iterations)
		
		log.Printf("添加%d个词耗时: %v", tc.count, addTime)
		log.Printf("1000次检查总耗时: %v", checkTime)
		log.Printf("平均每次检查耗时: %v", avgCheckTime)
		
		// 详细分析
		fmt.Printf("添加时间: %v\n", addTime)
		fmt.Printf("检查时间: %v (平均: %v)\n", checkTime, avgCheckTime)
		
		// 测试匹配结果
		contains, matches := ac.Check(testText)
		fmt.Printf("是否包含敏感词: %v\n", contains)
		fmt.Printf("匹配数量: %d\n", len(matches))
	}
	
	fmt.Println("\n性能分析完成!")
}

func generateWords(count int) []string {
	words := make([]string, count)
	for i := 0; i < count; i++ {
		words[i] = fmt.Sprintf("word%d", i)
	}
	return words
}

func generateText(length int) string {
	text := ""
	for i := 0; i < length; i++ {
		text += fmt.Sprintf("text%d ", i%100)
	}
	return text
}