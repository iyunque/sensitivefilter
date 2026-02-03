package main

import (
	"fmt"
	"log"

	"sensitivefilter/pkg/filter"
	"sensitivefilter/pkg/trie"
)

func main() {
	fmt.Println("测试AC自动机正确性...")
	
	// 测试用例
	testCases := []struct {
		name     string
		words    []string
		text     string
		expected bool
	}{
		{
			name:     "简单匹配",
			words:    []string{"hello", "world"},
			text:     "hello world",
			expected: true,
		},
		{
			name:     "无匹配",
			words:    []string{"hello", "world"},
			text:     "good morning",
			expected: false,
		},
		{
			name:     "部分匹配",
			words:    []string{"he", "hell", "hello"},
			text:     "hello world",
			expected: true,
		},
		{
			name:     "重叠匹配",
			words:    []string{"abc", "bcd", "cde"},
			text:     "abcde",
			expected: true,
		},
	}
	
	for _, tc := range testCases {
		fmt.Printf("\n=== 测试: %s ===\n", tc.name)
		
		// 测试Trie树
		t := trie.NewSensitiveWordTrie()
		for _, word := range tc.words {
			t.AddWord(word, "test", "测试分类", 1)
		}
		trieResult := t.Contains(tc.text)
		
		// 测试AC自动机
		ac := filter.NewACAutomaton()
		for _, word := range tc.words {
			ac.AddWord(word, "test", "测试分类", 1)
		}
		acResult := ac.Contains(tc.text)
		
		fmt.Printf("Trie树结果: %v\n", trieResult)
		fmt.Printf("AC自动机结果: %v\n", acResult)
		fmt.Printf("期望结果: %v\n", tc.expected)
		
		if trieResult != tc.expected {
			log.Printf("错误: Trie树结果不符合期望")
		}
		if acResult != tc.expected {
			log.Printf("错误: AC自动机结果不符合期望")
		}
		if trieResult != acResult {
			log.Printf("错误: Trie树和AC自动机结果不一致")
		}
		
		// 详细匹配信息
		trieMatches := t.Search(tc.text)
		acMatches := ac.Search(tc.text)
		
		fmt.Printf("Trie树匹配数: %d\n", len(trieMatches))
		fmt.Printf("AC自动机匹配数: %d\n", len(acMatches))
		
		if len(trieMatches) != len(acMatches) {
			log.Printf("警告: 匹配数量不一致")
			fmt.Println("Trie树匹配:", trieMatches)
			fmt.Println("AC自动机匹配:", acMatches)
		}
	}
	
	fmt.Println("\n测试完成!")
}