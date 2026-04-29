package ai

import (
	"ElderCare/config"
	"ElderCare/data"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
)

// Res 聊天记录结构体
type Res struct {
	ChatId string        `json:"chatId"`
	Obj    string        `json:"obj"`
	Value  []interface{} `json:"value"`
}

// HumanAndAi 自定义结构体来强制顺序
type HumanAndAi struct {
	Human interface{} `json:"human"`
	AI    interface{} `json:"ai"`
}

// GetUserAskInfo 获取AI回复内容，返回为段落格式
func GetUserAskInfo(uuid string) (string, error) {
	// 从 chatitems 集合中读取AI的回复
	cur, err := data.FastGptChatItems.Find(context.Background(), bson.M{"chatId": uuid, "obj": "AI"})
	if err != nil {
		log.Println("Find err:", err)
		return "", errors.New("find error")
	}
	defer cur.Close(context.Background())

	var items []Res
	if err = cur.All(context.Background(), &items); err != nil {
		log.Println("All err:", err)
		return "", errors.New("all error")
	}

	if len(items) == 0 {
		return "", errors.New("no AI response")
	}

	// 提取所有AI回复内容并拼接
	var paragraph strings.Builder
	for _, item := range items {
		for _, val := range item.Value {
			aiData := convertToStandardJson(val)
			text := extractTextContent(aiData)
			if text != "" {
				if paragraph.Len() > 0 {
					paragraph.WriteString("\n")
				}
				paragraph.WriteString(text)
			}
		}
	}

	result := paragraph.String()
	if result == "" {
		return "", errors.New("no AI content")
	}

	return result, nil
}

// extractTextContent 从各种数据结构中提取文本内容
func extractTextContent(data interface{}) string {
	// 情况1: 直接是字符串
	if str, ok := data.(string); ok {
		return str
	}

	// 情况2: map[string]interface{} 类型
	if m, ok := data.(map[string]interface{}); ok {
		// 处理 MongoDB 特殊结构 {Key: xxx, Value: xxx}
		if key, keyExists := m["Key"]; keyExists {
			if keyStr, ok := key.(string); ok {
				if keyStr == "text" || keyStr == "content" {
					if value, valueExists := m["Value"]; valueExists {
						return extractTextContent(value)
					}
				}
			}
		}

		// 优先查找 content 字段
		if content, exists := m["content"]; exists {
			if str, ok := content.(string); ok {
				return str
			}
		}
		// 查找 text 字段
		if text, exists := m["text"]; exists {
			if str, ok := text.(string); ok {
				return str
			}
			// text 可能是数组，递归处理
			return extractTextContent(text)
		}
		// 查找 message 字段
		if message, exists := m["message"]; exists {
			if str, ok := message.(string); ok {
				return str
			}
		}
		// 查找 value 字段
		if value, exists := m["value"]; exists {
			return extractTextContent(value)
		}
	}

	// 情况3: 数组类型，递归处理每个元素
	if arr, ok := data.([]interface{}); ok {
		var combined strings.Builder
		for _, item := range arr {
			text := extractTextContent(item)
			if text != "" {
				if combined.Len() > 0 {
					combined.WriteString(" ")
				}
				combined.WriteString(text)
			}
		}
		return combined.String()
	}

	return ""
}

// getMapKeys 获取map的所有key
func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// convertToStandardJson 通过JSON marshal/unmarshal将MongoDB数据转换为标准格式
func convertToStandardJson(data interface{}) interface{} {
	// 先marshal成JSON字节
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return data
	}
	// 再unmarshal回interface{}，这样会得到标准的map和slice
	var result interface{}
	err = json.Unmarshal(jsonBytes, &result)
	if err != nil {
		return data
	}
	return result
}

// AskAiSumUpInquiry 调用 AI 模型，将用户提问信息总结成一句话
func AskAiSumUpInquiry(record string) (string, error) {
	// 获取 AI 配置
	ai := config.LoadConfig.AI

	// 准备请求数据
	requestData := map[string]interface{}{
		"model": ai.Model,
		"messages": []map[string]string{
			{"role": "system", "content": ai.Prompt.SumUpInquiry},
			{"role": "user", "content": record},
		},
	}

	// 序列化请求数据
	requestDataBytes, err := json.Marshal(requestData)
	// 处理序列化错误
	if err != nil {
		log.Println("json.Marshal err:", err)
		return "", err
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest(http.MethodPost, ai.Url, bytes.NewBuffer(requestDataBytes))
	if err != nil {
		log.Println("http.NewRequest err:", err)
		return "", err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", ai.Authorization)

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Println("client.Do err:", err)
		return "", err
	}
	defer resp.Body.Close()

	// 读取响应数据
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("io.ReadAll err:", err)
		return "", err
	}

	// 解析响应 JSON
	var responseData map[string]interface{}
	if err = json.Unmarshal(body, &responseData); err != nil {
		log.Println("json.Unmarshal err:", err)
		return "", err
	}

	// 提取 `choices` 字段
	choices, ok := responseData["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		log.Println("Invalid choices format")
		return "", errors.New("invalid response format")
	}

	// 提取 `message` 字段
	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		log.Println("Invalid choice structure")
		return "", errors.New("invalid response structure")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		log.Println("Invalid message format")
		return "", errors.New("invalid response format")
	}

	// 返回内容
	content, ok := message["content"].(string)
	if !ok {
		log.Println("Content field missing")
		return "", errors.New("missing content field")
	}

	return content, nil
}

// ClearChatRecord 清除聊天记录
func ClearChatRecord(uuid string) error {
	// 根据用户uuid删除所有相关记录
	_, err := data.FastGptChatItems.DeleteMany(context.Background(), bson.M{"chatId": uuid})
	if err != nil {
		log.Println("DeleteMany err:", err)
	}
	if _, err := data.FastGptChats.DeleteMany(context.Background(), bson.M{"chatId": uuid}); err != nil {
		log.Println("DeleteMany err:", err)
	}
	return err
}
