package main

import (
	"fmt"
	"strings"

	elastic "github.com/olivere/elastic/v7"
)

func main() {
	// 初始化一个空的Elasticsearch查询数组，用于存储所有should条件
	shouldArr := []elastic.Query{}
	// 定义要搜索的关键词
	keyword := "测试"
	// 初始化关键词数组
	keywords := []string{}
	// 将完整关键词添加到关键词数组
	keywords = append(keywords, keyword)
	// 将关键词拆分为单个字符，并添加到关键词数组
	for _, s := range strings.Split(keyword, "") {
		keywords = append(keywords, s)
	}
	// 遍历关键词数组，为每个关键词生成多个查询条件
	for i, s := range keywords {
		// 设置基础boost因子
		xx := float64(1)
		// 如果是第一个关键词（完整关键词），提高boost因子
		if i == 0 {
			xx = 2
		}
		// 向shouldArr添加多个查询条件
		shouldArr = append(shouldArr,
			// 对item_info.title字段进行匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchQuery("item_info.title", s))).Boost(1000000*xx),
			// 对item_info.title字段进行短语匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchPhraseQuery("item_info.title", s))).Boost(1000000*xx),
			// 对item_info.title_synonym字段进行匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchQuery("item_info.title_synonym", s))).Boost(1000000*xx),
			// 对item_info.title_synonym字段进行短语匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchPhraseQuery("item_info.title_synonym", s))).Boost(1000000*xx),
			// 对item_info.description字段进行匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchQuery("item_info.description", s))).Boost(1000000*xx),
			// 对item_info.description字段进行短语匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchPhraseQuery("item_info.description", s))).Boost(1000000*xx),
			// 对item_info.description_synonym字段进行匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchQuery("item_info.description_synonym", s))).Boost(1000000*xx),
			// 对item_info.description_synonym字段进行短语匹配查询，boost值为1000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewMatchPhraseQuery("item_info.description_synonym", s))).Boost(1000000*xx),
			// 对labels.label字段进行匹配查询，boost值为100000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("labels", elastic.NewMatchQuery("labels.label", s))).Boost(100000*xx),
			// 对labels.label字段进行短语匹配查询，boost值为100000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("labels", elastic.NewMatchPhraseQuery("labels.label", s))).Boost(100000*xx),
			// 对labels.label_synonym字段进行匹配查询，boost值为100000*xx（用户选中的代码行）
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("labels", elastic.NewMatchQuery("labels.label_synonym", s))).Boost(100000*xx),
			// 对labels.label_synonym字段进行短语匹配查询，boost值为100000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("labels", elastic.NewMatchPhraseQuery("labels.label_synonym", s))).Boost(100000*xx),
			// 对item_info.description_keyword字段进行通配符查询，boost值为2000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewWildcardQuery("item_info.description_keyword", "*"+s+"*"))).Boost(2000000*xx),
			// 对item_info.title_keyword字段进行通配符查询，boost值为2000000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("item_info", elastic.NewWildcardQuery("item_info.title_keyword", "*"+s+"*"))).Boost(2000000*xx),
			// 对labels.label_keyword字段进行通配符查询，boost值为200000*xx
			elastic.NewConstantScoreQuery(elastic.NewNestedQuery("labels", elastic.NewWildcardQuery("labels.label_keyword", "*"+s+"*"))).Boost(200000*xx),
		)
	}

	// 构建布尔查询，包含所有should条件和must条件
	queryDSL := elastic.NewBoolQuery().Should(
		shouldArr...,
	).Must(
		// 过滤条件：item_info.is_on_shelf必须为0
		elastic.NewNestedQuery("item_info", elastic.NewTermQuery("item_info.is_on_shelf", 0)),
		// 过滤条件：item_info.user_on_shelf必须为0
		elastic.NewNestedQuery("item_info", elastic.NewTermQuery("item_info.user_on_shelf", 0)),
		// 过滤条件：item_info.progress必须为"8"
		elastic.NewNestedQuery("item_info", elastic.NewTermQuery("item_info.progress", "8")),
	)

	// 创建搜索源，设置查询条件、返回数量和排序规则
	// 创建Elasticsearch搜索源对象，用于构建完整的搜索请求
	searchSource := elastic.NewSearchSource().
		// 设置搜索查询条件，使用之前构建的布尔查询(queryDSL)
		Query(queryDSL).
		// 设置分页起始位置，从第0条记录开始(ES索引从0开始)
		From(0).
		// 设置返回结果数量，只返回2条记录
		Size(2).
		// 设置排序规则：首先按相关性得分(_score)降序排列，false表示降序
		Sort("_score", false).
		// 其次按模型评分(model_score)降序排列
		Sort("model_score", false).
		// 最后按创建时间(created_unix)降序排列
		Sort("created_unix", false)
	// 将搜索源转换为JSON
	srcJson, _ := searchSource.MarshalJSON()
	// 打印生成的JSON DSL
	fmt.Println(string(srcJson))
}
