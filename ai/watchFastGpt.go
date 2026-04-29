package ai

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	clients   = make(map[*websocket.Conn]bool) // 存储所有连接的客户端
	clientsMu sync.RWMutex                     // 保护 clients 的读写锁
	broadcast = make(chan interface{}, 100)    // 带缓冲的广播消息通道
	upgrader  = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			// 允许所有来源的 WebSocket 连接
			return true
		},
	}
)

// WebSocketController 处理 WebSocket 连接
type WebSocketController struct {
	beego.Controller
}

// HandleConnections 处理 WebSocket 连接请求
func (c *WebSocketController) HandleConnections() {
	ws, err := upgrader.Upgrade(c.Ctx.ResponseWriter, c.Ctx.Request, nil)
	if err != nil {
		log.Printf("Failed to set websocket upgrade: %+v", err)
		return
	}
	defer c.cleanupConnection(ws)

	c.registerClient(ws)

	for {
		_, _, err := ws.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}
	}
}

// HandleConnectionsWrapper 包装器函数供外部调用
func HandleConnections(ctrl *beego.Controller) {
	wsCtrl := &WebSocketController{Controller: *ctrl}
	wsCtrl.HandleConnections()
}

// registerClient 注册新客户端
func (c *WebSocketController) registerClient(ws *websocket.Conn) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	clients[ws] = true
	log.Printf("New client connected. Total clients: %d", len(clients))
}

// cleanupConnection 清理连接
func (c *WebSocketController) cleanupConnection(ws *websocket.Conn) {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	delete(clients, ws)
	ws.Close()
	log.Printf("Client disconnected. Total clients: %d", len(clients))
}

// HandleMessages 广播消息给所有客户端
func HandleMessages() {
	for msg := range broadcast {
		bytesData, err := json.Marshal(msg)
		if err != nil {
			log.Printf("Error marshaling message: %v", err)
			continue
		}

		clientsMu.RLock()
		for client := range clients {
			if err := client.WriteMessage(websocket.TextMessage, bytesData); err != nil {
				log.Printf("Error sending message: %v", err)
				client.Close()
				clientsMu.RUnlock()
				clientsMu.Lock()
				delete(clients, client)
				clientsMu.Unlock()
				clientsMu.RLock()
			}
		}
		clientsMu.RUnlock()
	}
}

// WatchChanges 监听 MongoDB 变更
func WatchChanges(collection *mongo.Collection) {
	pipeline := mongo.Pipeline{}
	cs, err := collection.Watch(context.Background(), pipeline)
	if err != nil {
		log.Printf("Error starting Change Stream: %v", err)
		return
	}
	defer cs.Close(context.Background())

	log.Println("Starting MongoDB change stream watcher...")

	for cs.Next(context.Background()) {
		var changeEvent bson.M
		if err := cs.Decode(&changeEvent); err != nil {
			log.Printf("Error decoding change event: %v", err)
			continue
		}

		processChangeEvent(changeEvent)
	}

	if err := cs.Err(); err != nil {
		log.Printf("Error in change stream: %v", err)
	}
}

// processChangeEvent 处理变更事件
func processChangeEvent(changeEvent bson.M) {
	fullDocument, ok := changeEvent["fullDocument"].(bson.M)
	if !ok {
		log.Println("fullDocument not found in changeEvent")
		return
	}

	chatId, ok := fullDocument["chatId"].(string)
	if !ok {
		log.Println("chatId not found in fullDocument")
		return
	}

	obj, ok := fullDocument["obj"].(string)
	if !ok || obj != "Human" {
		return
	}

	log.Println("chatId detected: " + chatId)
	broadcast <- map[string]interface{}{
		"code":   200,
		"msg":    "success",
		"chatId": chatId,
	}
}
