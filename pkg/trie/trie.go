package trie

import (
	"strings"
	"unicode/utf8"
)

// TrieNode Trie树节点
type TrieNode struct {
	children      map[rune]*TrieNode // 子节点
	isEnd         bool               // 是否结束节点
	category      string             // 敏感词分类
	categoryLabel string             // 敏感词分类显示名称
	level         int                // 敏感级别
}

// NewTrieNode 创建新的Trie节点
func NewTrieNode() *TrieNode {
	return &TrieNode{
		children:      make(map[rune]*TrieNode),
		isEnd:         false,
		category:      "",
		categoryLabel: "",
		level:         1,
	}
}

// SensitiveWordTrie 敏感词Trie树
type SensitiveWordTrie struct {
	root *TrieNode
}

// NewSensitiveWordTrie 创建新的敏感词Trie树
func NewSensitiveWordTrie() *SensitiveWordTrie {
	return &SensitiveWordTrie{
		root: NewTrieNode(),
	}
}

// AddWord 添加敏感词到Trie树
func (t *SensitiveWordTrie) AddWord(word, category, categoryLabel string, level int) {
	if word == "" {
		return
	}

	node := t.root
	// 将字符串转换为rune处理中文字符
	for _, char := range word {
		if node.children[char] == nil {
			node.children[char] = NewTrieNode()
		}
		node = node.children[char]
	}
	node.isEnd = true
	node.category = category
	node.categoryLabel = categoryLabel
	node.level = level
}

// RemoveWord 从Trie树中移除敏感词
func (t *SensitiveWordTrie) RemoveWord(word string) bool {
	if word == "" {
		return false
	}

	// 先查找单词是否存在
	if !t.Contains(word) {
		return false
	}

	// 递归删除节点
	return t.removeHelper(t.root, word, 0)
}

// removeHelper 递归删除辅助函数
func (t *SensitiveWordTrie) removeHelper(node *TrieNode, word string, index int) bool {
	if index == len(word) {
		if !node.isEnd {
			return false
		}
		node.isEnd = false
		node.category = ""
		node.categoryLabel = ""
		node.level = 1
		return len(node.children) == 0
	}

	char := rune(word[index])
	child, exists := node.children[char]
	if !exists {
		return false
	}

	shouldDeleteChild := t.removeHelper(child, word, index+1)
	if shouldDeleteChild {
		delete(node.children, char)
		return len(node.children) == 0 && !node.isEnd
	}

	return false
}

// Contains 检查是否包含某个敏感词
func (t *SensitiveWordTrie) Contains(word string) bool {
	node := t.root
	for _, char := range word {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}
	return node.isEnd
}

// MatchResult 匹配结果
type MatchResult struct {
	Word          string `json:"word"`           // 匹配到的敏感词
	Category      string `json:"category"`       // 分类
	CategoryLabel string `json:"category_label"` // 分类显示名称
	Level         int    `json:"level"`          // 敏感级别
	Start         int    `json:"start"`          // 起始位置
	End           int    `json:"end"`            // 结束位置
}

// FindAll 查找文本中的所有敏感词
func (t *SensitiveWordTrie) FindAll(text string) []MatchResult {
	var results []MatchResult
	runes := []rune(text)
	length := len(runes)

	for i := 0; i < length; i++ {
		node := t.root
		for j := i; j < length; j++ {
			char := runes[j]
			if node.children[char] == nil {
				break
			}
			node = node.children[char]
			if node.isEnd {
				// 将rune位置转换为字节位置
				startByte := len(string(runes[:i]))
				endByte := len(string(runes[:j+1]))

				results = append(results, MatchResult{
					Word:          string(runes[i : j+1]),
					Category:      node.category,
					CategoryLabel: node.categoryLabel,
					Level:         node.level,
					Start:         startByte,
					End:           endByte,
				})
				// 找到后可以继续查找更长的匹配（如"习近平"和"习近平思想"）
			}
		}
	}

	return results
}

// Replace 替换文本中的敏感词为指定字符
func (t *SensitiveWordTrie) Replace(text string, replaceChar rune) (string, []MatchResult) {
	results := t.FindAll(text)
	if len(results) == 0 {
		return text, results
	}

	runes := []rune(text)
	// 创建一个标记数组，标记哪些位置需要替换
	replaceMask := make([]bool, len(runes))

	for _, result := range results {
		// 将字节位置转换回rune位置
		startRunes := utf8.RuneCountInString(text[:result.Start])
		endRunes := utf8.RuneCountInString(text[:result.End])

		for i := startRunes; i < endRunes; i++ {
			replaceMask[i] = true
		}
	}

	// 构建替换后的字符串
	var resultRunes []rune
	for i, char := range runes {
		if replaceMask[i] {
			resultRunes = append(resultRunes, replaceChar)
		} else {
			resultRunes = append(resultRunes, char)
		}
	}

	return string(resultRunes), results
}

// Check 检查文本是否包含敏感词
func (t *SensitiveWordTrie) Check(text string) (bool, []MatchResult) {
	results := t.FindAll(text)
	return len(results) > 0, results
}

// Clear 清空Trie树
func (t *SensitiveWordTrie) Clear() {
	t.root = NewTrieNode()
}

// GetWordCount 获取Trie树中的单词数量
func (t *SensitiveWordTrie) GetWordCount() int {
	return t.countWords(t.root)
}

// countWords 递归统计单词数量
func (t *SensitiveWordTrie) countWords(node *TrieNode) int {
	count := 0
	if node.isEnd {
		count++
	}
	for _, child := range node.children {
		count += t.countWords(child)
	}
	return count
}

// GetAllWords 获取所有敏感词
func (t *SensitiveWordTrie) GetAllWords() []struct {
	Word          string
	Category      string
	CategoryLabel string
	Level         int
} {
	var words []struct {
		Word          string
		Category      string
		CategoryLabel string
		Level         int
	}
	t.collectWords(t.root, "", &words)
	return words
}

// collectWords 递归收集所有单词
func (t *SensitiveWordTrie) collectWords(node *TrieNode, prefix string, words *[]struct {
	Word          string
	Category      string
	CategoryLabel string
	Level         int
}) {
	if node.isEnd {
		*words = append(*words, struct {
			Word          string
			Category      string
			CategoryLabel string
			Level         int
		}{
			Word:          prefix,
			Category:      node.category,
			CategoryLabel: node.categoryLabel,
			Level:         node.level,
		})
	}
	for char, child := range node.children {
		t.collectWords(child, prefix+string(char), words)
	}
}

// Optimize 优化Trie树内存使用
func (t *SensitiveWordTrie) Optimize() {
	t.optimizeNode(t.root)
}

// optimizeNode 递归优化节点
func (t *SensitiveWordTrie) optimizeNode(node *TrieNode) {
	// 如果节点只有一个子节点且不是结束节点，可以考虑合并
	// 这里实现简单的优化：压缩单链
	for char, child := range node.children {
		t.optimizeNode(child)
		// 可以添加更复杂的优化逻辑
		_ = char // 避免未使用变量警告
	}
}

// BuildFromWords 从单词列表构建Trie树
func (t *SensitiveWordTrie) BuildFromWords(words []struct {
	Word          string
	Category      string
	CategoryLabel string
	Level         int
}) {
	t.Clear()
	for _, w := range words {
		t.AddWord(w.Word, w.Category, w.CategoryLabel, w.Level)
	}
}

// IsSensitive 快速检查是否敏感（不返回具体匹配信息）
func (t *SensitiveWordTrie) IsSensitive(text string) bool {
	runes := []rune(text)
	length := len(runes)

	for i := 0; i < length; i++ {
		node := t.root
		for j := i; j < length; j++ {
			char := runes[j]
			if node.children[char] == nil {
				break
			}
			node = node.children[char]
			if node.isEnd {
				return true
			}
		}
	}
	return false
}

// FilterText 过滤文本，返回过滤后的文本和匹配结果
func (t *SensitiveWordTrie) FilterText(text string) (string, bool, []MatchResult) {
	filteredText, results := t.Replace(text, '*')
	return filteredText, len(results) > 0, results
}

// GetCategories 获取所有分类
func (t *SensitiveWordTrie) GetCategories() map[string]int {
	categories := make(map[string]int)
	t.collectCategories(t.root, &categories)
	return categories
}

// collectCategories 递归收集分类信息
func (t *SensitiveWordTrie) collectCategories(node *TrieNode, categories *map[string]int) {
	if node.isEnd && node.category != "" {
		(*categories)[node.category]++
	}
	for _, child := range node.children {
		t.collectCategories(child, categories)
	}
}

// LoadFromMap 从map加载敏感词
func (t *SensitiveWordTrie) LoadFromMap(wordMap map[string]struct {
	Category      string
	CategoryLabel string
	Level         int
}) {
	t.Clear()
	for word, info := range wordMap {
		t.AddWord(word, info.Category, info.CategoryLabel, info.Level)
	}
}

// ToMap 转换为map格式
func (t *SensitiveWordTrie) ToMap() map[string]struct {
	Category      string
	CategoryLabel string
	Level         int
} {
	result := make(map[string]struct {
		Category      string
		CategoryLabel string
		Level         int
	})
	words := t.GetAllWords()
	for _, word := range words {
		result[word.Word] = struct {
			Category      string
			CategoryLabel string
			Level         int
		}{
			Category:      word.Category,
			CategoryLabel: word.CategoryLabel,
			Level:         word.Level,
		}
	}
	return result
}

// BatchAddWords 批量添加敏感词
func (t *SensitiveWordTrie) BatchAddWords(words []string, category, categoryLabel string, level int) {
	for _, word := range words {
		t.AddWord(strings.TrimSpace(word), category, categoryLabel, level)
	}
}
