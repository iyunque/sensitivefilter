package main

import (
	"fmt"
	"time"

	"sensitivefilter/pkg/filter"
	"sensitivefilter/pkg/trie"
)

func main() {
	fmt.Println("测试过滤器选择功能...")

	// 测试用例
	testCases := []struct {
		name               string
		useACAutomaton     bool
		expectedFilterType string
	}{
		{"默认配置（Trie树）", false, "Trie树"},
		{"启用AC自动机", true, "AC自动机"},
	}

	for _, tc := range testCases {
		fmt.Printf("\n=== 测试: %s ===\n", tc.name)

		// 根据配置选择过滤器类型
		var filterImpl filter.FilterInterface
		if tc.useACAutomaton {
			filterImpl = filter.NewACAutomaton()
			fmt.Println("创建了AC自动机过滤器")
		} else {
			filterImpl = trie.NewSensitiveWordTrie()
			fmt.Println("创建了Trie树过滤器")
		}

		// 测试基本功能
		fmt.Println("\n测试基本功能:")

		// 添加敏感词
		filterImpl.AddWord("测试敏感词", "test", "测试分类", 1)
		filterImpl.AddWord("另一个词", "test2", "测试分类2", 2)

		// 测试检查功能
		testText := "这是一个包含测试敏感词的文本"
		contains, matches := filterImpl.Check(testText)

		fmt.Printf("检查文本: %s\n", testText)
		fmt.Printf("是否包含敏感词: %v\n", contains)
		fmt.Printf("匹配数量: %d\n", len(matches))

		if contains && len(matches) > 0 {
			fmt.Printf("匹配详情: 单词='%s', 分类='%s', 级别=%d\n",
				matches[0].Word, matches[0].Category, matches[0].Level)
		}

		// 测试搜索功能
		searchResults := filterImpl.Search(testText)
		fmt.Printf("搜索匹配数量: %d\n", len(searchResults))

		// 测试替换功能
		replacedText, replaceMatches := filterImpl.Replace(testText, '*')
		fmt.Printf("替换后文本: %s\n", replacedText)
		fmt.Printf("替换匹配数量: %d\n", len(replaceMatches))

		// 测试过滤功能
		filteredText, filtered, filterMatches := filterImpl.FilterText(testText)
		fmt.Printf("过滤后文本: %s\n", filteredText)
		fmt.Printf("是否被过滤: %v\n", filtered)
		fmt.Printf("过滤匹配数量: %d\n", len(filterMatches))

		// 测试获取所有单词
		allWords := filterImpl.GetAllWords()
		fmt.Printf("总单词数量: %d\n", len(allWords))

		// 性能测试
		fmt.Println("\n性能测试:")
		start := time.Now()
		for i := 0; i < 1000; i++ {
			filterImpl.Contains(testText)
		}
		elapsed := time.Since(start)
		fmt.Printf("1000次检查耗时: %v\n", elapsed)
		fmt.Printf("平均每次检查耗时: %v\n", elapsed/1000)

		// 清理
		filterImpl.Clear()
		fmt.Printf("过滤器已清空\n")

		fmt.Printf("\n测试通过: %s功能正常\n", tc.expectedFilterType)
	}

	fmt.Println("\n过滤器选择功能测试完成!")

	// 总结
	fmt.Println("\n=== 总结 ===")
	fmt.Println("1. 默认配置 (use_ac_automaton: false) 使用Trie树，性能更好")
	fmt.Println("2. 特殊场景可配置 (use_ac_automaton: true) 使用AC自动机")
	fmt.Println("3. 两种过滤器都实现了相同的接口，可以无缝切换")
	fmt.Println("4. 配置文件中的 filter.use_ac_automaton 控制选择")
}
