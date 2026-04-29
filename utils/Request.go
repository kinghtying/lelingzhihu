package utils

import (
	"ElderCare/constant"
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"github.com/thedevsaddam/gojsonq"
)

type returnDataStruct struct {
	Ret  int         `json:"ret"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"` //`json:map`
}

func CommonEq(funcName string, contractName string, contractAddress string, abi string, funcParam []interface{}) string {
	requestData := map[string]interface{}{
		"user":            constant.User,
		"contractName":    contractName,
		"contractAddress": contractAddress,
		"funcName":        funcName,
		"contractAbi":     json.RawMessage(abi),
		"funcParam":       funcParam,
		"groupId":         1,
		"useCns":          false,
		"useAes":          false,
		"cnsName":         contractName,
		"version":         "",
	}
	requestDataBytes, _ := json.Marshal(requestData)
	req, err := http.NewRequest(http.MethodPost, constant.WeBASEUrl, bytes.NewBuffer(requestDataBytes))
	if err != nil {
		fmt.Println("创建HTTP请求错误:", err)
		return ""
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("发送HTTP请求错误:", err)
		return ""
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("读取响应主体错误:", err)
		return ""
	}
	if err != nil {
		fmt.Println("读取响应主体错误:", err)
		return ""
	}
	return string(body)
}

func GetJsonVal(body string, key string) interface{} {
	data := gojsonq.New().JSONString(body)
	val := data.Find(key)
	if val == nil {
		return ""
	}
	return val
}

func Send_json(ret int, msg string, data interface{}) []byte {

	retu, err := json.Marshal(returnDataStruct{
		Ret:  ret,
		Msg:  msg,
		Data: data,
	})
	if err != nil {
		fmt.Println("error:", err)
	}
	return retu
}
func Send_custom_json(ret int, data_key string, data interface{}) []byte {
	response := make(map[string]interface{})
	response["ret"] = ret
	response[data_key] = data
	retu, err := json.Marshal(response)
	if err != nil {
		fmt.Println("error:", err)
	}
	return retu
}
