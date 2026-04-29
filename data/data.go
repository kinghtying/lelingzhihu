package data

import (
	"ElderCare/config"
	"context"
	"log"
	"sync"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	Cli              *mongo.Client
	FastGptChatItems *mongo.Collection
	FastGptChats     *mongo.Collection
	once             sync.Once
)

func InitMongoDB() {
	once.Do(func() {
		// 确保配置已加载
		if config.LoadConfig == nil {
			log.Fatal("Config is not initialized")
		}

		// 初始化MongoDB连接
		Cli = NewMongo()
		if Cli == nil {
			log.Fatal("Failed to initialize MongoDB connection")
		}

		// 初始化集合
		FastGptChatItems = NewFastGptChatItems()
		FastGptChats = NewFastGptChats()

		log.Println("MongoDB initialized successfully")
	})
}

func NewMongo(url ...string) *mongo.Client {
	currentUrl := config.LoadConfig.Mongo.Url
	if len(url) > 0 {
		currentUrl = url[0]
	}

	if currentUrl == "" {
		log.Fatal("MongoDB URL is empty in config")
	}

	clientOptions := options.Client().ApplyURI(currentUrl)
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal("MongoDB connection error:", err)
	}

	if err = client.Ping(context.TODO(), nil); err != nil {
		log.Fatal("MongoDB ping failed:", err)
	}

	return client
}

func NewFastGptChatItems() *mongo.Collection {
	if Cli == nil {
		log.Fatal("MongoDB client is not initialized")
	}
	return Cli.Database("fastgpt").Collection("chatitems")
}

func NewFastGptChats() *mongo.Collection {
	if Cli == nil {
		log.Fatal("MongoDB client is not initialized")
	}
	return Cli.Database("fastgpt").Collection("chats")
}
