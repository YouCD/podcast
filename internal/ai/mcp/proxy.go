package mcp

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"podcast/pkg/types"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/client/transport"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/youcd/toolkit/log"
)

var (
	mcpProxy *McpProxy
	once     sync.Once

	errToolNotFound   = errors.New("tool not found")
	errClientNotFound = errors.New("client not found")
	errMcpURLMissing  = errors.New("MCP 客户端 URL 不存在")
)

type McpProxy struct {
	clientMap map[string]*client.Client
	cacheTool map[string]string
	urlMap    map[string]*types.Mcp // 保存URL用于重连
	mutex     sync.RWMutex          // 保护clientMap的并发访问
}

func InitMcpProxy(ctx context.Context, mcpProxyConfig map[string]*types.Mcp) *McpProxy {
	clientMap := make(map[string]*client.Client)
	cacheTool := make(map[string]string)
	urlMap := make(map[string]*types.Mcp)

	once.Do(func() {
		for key, mcp := range mcpProxyConfig {
			log.WithCtx(ctx).Infof("正在初始化MCP客户端: %s", key)
			c, err := newClient(ctx, mcp)
			if err != nil {
				log.WithCtx(ctx).Errorf("Failed to init MCP client: %v", err)
				continue
			}
			clientMap[key] = c
		}
		mcpProxy = &McpProxy{
			clientMap: clientMap,
			cacheTool: cacheTool,
			urlMap:    urlMap,
		}
	})
	log.WithCtx(ctx).Infof("启动MCP代理,代理数量: %d", len(clientMap))

	// 启动健康检查协程
	go mcpProxy.healthCheck(ctx)

	return mcpProxy
}

func (m *McpProxy) ListTools(ctx context.Context) ([]*mcp.Tool, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	var tools []*mcp.Tool
	for clientName, mClient := range m.clientMap {
		log.WithCtx(ctx).Infof("正在获取 %s 的工具列表", clientName)
		listTools, err := mClient.ListTools(ctx, mcp.ListToolsRequest{})
		if err != nil {
			log.WithCtx(ctx).Debugf("Failed to list tools for %s: %v", clientName, err)
			continue
		}
		for _, t := range listTools.Tools {
			m.cacheTool[t.Name] = clientName
			tools = append(tools, &t)
		}
	}
	return tools, nil
}

func (m *McpProxy) CallTool(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	m.mutex.RLock()
	cName, ok := m.cacheTool[request.Params.Name]
	m.mutex.RUnlock()

	if !ok {
		return nil, errToolNotFound
	}

	// 先尝试获取客户端
	mcpClient, err := m.GetClientByNme(cName)
	if err != nil {
		// 如果获取失败，尝试重新连接
		mcpClient, err = m.reconnectWithLock(ctx, cName, err)
		if err != nil {
			return nil, err
		}
	}

	result, err := mcpClient.CallTool(ctx, request)
	if err != nil {
		// 如果调用失败，可能是连接问题，尝试重新连接并重试一次
		return m.reconnectAndRetry(ctx, cName, request, err)
	}
	return result, nil
}

func (m *McpProxy) GetClientByNme(name string) (*client.Client, error) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	if c, ok := m.clientMap[name]; ok {
		return c, nil
	}
	return nil, errClientNotFound
}

// reconnectWithLock 客户端获取失败后尝试重连，重连失败时返回原始错误
func (m *McpProxy) reconnectWithLock(ctx context.Context, cName string, originalErr error) (*client.Client, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	c, err := m.reconnectClient(ctx, cName)
	if err != nil {
		return nil, originalErr
	}
	return c, nil
}

// reconnectAndRetry 调用失败后重连客户端并重试工具调用一次
func (m *McpProxy) reconnectAndRetry(ctx context.Context, cName string, request mcp.CallToolRequest, originalErr error) (*mcp.CallToolResult, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	c, err := m.reconnectClient(ctx, cName)
	if err != nil {
		return nil, fmt.Errorf("调用 MCP 工具 %s 失败: %w", request.Params.Name, originalErr)
	}

	res, retryErr := c.CallTool(ctx, request)
	if retryErr != nil {
		return nil, fmt.Errorf("调用 MCP 工具 %s 失败（重连后重试）: %w", request.Params.Name, retryErr)
	}
	return res, nil
}

// reconnectClient 重连 MCP 客户端并更新客户端映射（调用方需持有写锁）
func (m *McpProxy) reconnectClient(ctx context.Context, cName string) (*client.Client, error) {
	url, exists := m.urlMap[cName]
	if !exists {
		return nil, errMcpURLMissing
	}
	log.WithCtx(ctx).Infof("重新连接 MCP 客户端 %s", cName)
	c, err := newClient(ctx, url)
	if err != nil {
		log.WithCtx(ctx).Errorf("Failed to reconnect to %s: %v", cName, err)
		return nil, fmt.Errorf("重连 MCP 客户端 %s 失败: %w", cName, err)
	}
	m.clientMap[cName] = c
	return c, nil
}

// healthCheck 定期检查客户端连接状态并尝试重连
func (m *McpProxy) healthCheck(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.WithCtx(ctx).Info("健康检查已停止")
			return
		case <-ticker.C:
			m.checkAndReconnect(ctx)
		}
	}
}

// checkAndReconnect 检查并重新连接失效的客户端
func (m *McpProxy) checkAndReconnect(ctx context.Context) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	for name, url := range m.urlMap {
		// 尝试通过一个轻量级操作检查连接是否有效
		cc, exists := m.clientMap[name]
		if !exists {
			log.WithCtx(ctx).Warnf("客户端 %s 不存在，尝试创建新连接", name)
			c, err := newClient(ctx, url)
			if err != nil {
				log.WithCtx(ctx).Warnf("创建客户端 %s 失败: %v", name, err)
				continue
			}
			m.clientMap[name] = c
			log.WithCtx(ctx).Infof("客户端 %s 创建成功", name)
			continue
		}

		// 检查现有连接
		_, err := cc.ListTools(ctx, mcp.ListToolsRequest{})
		if err != nil {
			log.WithCtx(ctx).Warnf("检测到客户端 %s 连接失效: %v，正在尝试重连...", name, err)

			// 尝试重新连接
			c, newErr := newClient(ctx, url)
			if newErr != nil {
				log.WithCtx(ctx).Warnf("重连客户端 %s 失败: %v", name, newErr)
				continue
			}
			m.clientMap[name] = c
			log.WithCtx(ctx).Infof("客户端 %s 重连成功", name)
		}
	}
}

func newClient(ctx context.Context, mcpInfo *types.Mcp) (*client.Client, error) {
	tr, err := transport.NewStreamableHTTP(
		mcpInfo.URL,
		transport.WithHTTPHeaders(mcpInfo.Headers),
	)
	if err != nil {
		log.WithCtx(ctx).Errorf("Failed to init SSE transport for %s: %v", mcpInfo.URL, err)
		return nil, fmt.Errorf("初始化 MCP 传输 %s 失败: %w", mcpInfo.URL, err)
	}

	mcpClient := client.NewClient(tr)

	if err := mcpClient.Start(ctx); err != nil {
		log.WithCtx(ctx).Errorf("Failed to start transport for %s: %v", mcpInfo.URL, err)
		return nil, fmt.Errorf("启动 MCP 客户端 %s 失败: %w", mcpInfo.URL, err)
	}
	if _, err := mcpClient.Initialize(ctx, mcp.InitializeRequest{}); err != nil {
		log.WithCtx(ctx).Errorf("MCP initialize error for %s: %v", mcpInfo.URL, err)
		return nil, fmt.Errorf("MCP 初始化 %s 失败: %w", mcpInfo.URL, err)
	}
	return mcpClient, nil
}
