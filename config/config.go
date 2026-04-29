/*
@Time : 2024/10/4 下午3:33
@Author : ljn
@File : config
@Software: GoLand
*/

package config

import (
	"io/ioutil"
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

var (
	LoadConfig *OriginConfig
)

type OriginConfig struct {
	Mongo struct {
		Url string `yaml:"url"`
	}
	AI struct {
		Url           string `yaml:"url"`
		Model         string `yaml:"model"`
		Authorization string `yaml:"authorization"`
		Prompt        struct {
			SumUpInquiry string `yaml:"sum_up_inquiry"`
		} `yaml:"prompt"`
		WatchMongoChat bool `yaml:"watch_mongo_chat"`
		OpenAiServer   bool `yaml:"open_ai_server"`
	} `yaml:"ai"`
}

func InitConfig(p ...string) *OriginConfig {
	path := "./config/config.yaml"
	if len(p) > 0 {
		path = p[0]
	}
	data, err := ioutil.ReadFile(path)
	if err != nil {
		log.Println(err)
		os.Exit(1)
	}
	var config OriginConfig
	if err = yaml.Unmarshal(data, &config); err != nil {
		log.Println(err)
		os.Exit(1)
	}

	LoadConfig = &config
	return LoadConfig
}
