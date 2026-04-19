package manager

import (
	"context"
	"fmt"
	"net"
	"sync"

	"google.golang.org/protobuf/types/known/emptypb"
)

type PluginServiceServer interface {
	Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error)
	Unregister(ctx context.Context, req *UnregisterRequest) (*emptypb.Empty, error)
	GetInfo(ctx context.Context, req *GetInfoRequest) (*PluginInfo, error)
	ListPlugins(ctx context.Context, req *emptypb.Empty) (*PluginList, error)
	GetConfig(ctx context.Context, req *GetConfigRequest) (*ConfigResponse, error)
	SetConfig(ctx context.Context, req *SetConfigRequest) (*emptypb.Empty, error)
	HealthCheck(ctx context.Context, req *emptypb.Empty) (*HealthResponse, error)
}

type RegisterRequest struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	APIs        []API  `json:"apis"`
}

type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type UnregisterRequest struct {
	Name string `json:"name"`
}

type API struct {
	Path    string   `json:"path"`
	Methods []string `json:"methods"`
}

type PluginInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	State       string `json:"state"`
	APIs        []API  `json:"apis"`
	StartTime   string `json:"start_time"`
}

type GetInfoRequest struct {
	Name string `json:"name"`
}

type PluginList struct {
	Plugins []*PluginInfo `json:"plugins"`
}

type GetConfigRequest struct {
	PluginName string `json:"plugin_name"`
	Key        string `json:"key"`
}

type ConfigResponse struct {
	PluginName string            `json:"plugin_name"`
	Data       map[string]string `json:"data"`
}

type SetConfigRequest struct {
	PluginName string            `json:"plugin_name"`
	Data       map[string]string `json:"data"`
}

type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type PluginRegistry struct {
	plugins map[string]*PluginInfo
	mu      sync.RWMutex
}

func NewPluginRegistry() *PluginRegistry {
	return &PluginRegistry{
		plugins: make(map[string]*PluginInfo),
	}
}

func (r *PluginRegistry) Register(p *PluginInfo) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.plugins[p.Name] = p
}

func (r *PluginRegistry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.plugins, name)
}

func (r *PluginRegistry) Get(name string) (*PluginInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.plugins[name]
	return p, ok
}

func (r *PluginRegistry) List() []*PluginInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	plugins := make([]*PluginInfo, 0, len(r.plugins))
	for _, p := range r.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

type GRPCServer struct {
	registry *PluginRegistry
	mu       sync.RWMutex
}

func NewGRPCServer() *GRPCServer {
	return &GRPCServer{
		registry: NewPluginRegistry(),
	}
}

func (s *GRPCServer) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	plugin := &PluginInfo{
		Name:        req.Name,
		Version:     req.Version,
		Description: req.Description,
		APIs:        req.APIs,
		State:       "Running",
	}

	s.registry.Register(plugin)

	return &RegisterResponse{
		Success: true,
		Message: "Plugin registered successfully",
	}, nil
}

func (s *GRPCServer) Unregister(ctx context.Context, req *UnregisterRequest) (*emptypb.Empty, error) {
	s.registry.Unregister(req.Name)
	return &emptypb.Empty{}, nil
}

func (s *GRPCServer) GetInfo(ctx context.Context, req *GetInfoRequest) (*PluginInfo, error) {
	plugin, ok := s.registry.Get(req.Name)
	if !ok {
		return nil, fmt.Errorf("plugin %s not found", req.Name)
	}
	return plugin, nil
}

func (s *GRPCServer) ListPlugins(ctx context.Context, req *emptypb.Empty) (*PluginList, error) {
	return &PluginList{
		Plugins: s.registry.List(),
	}, nil
}

func (s *GRPCServer) GetConfig(ctx context.Context, req *GetConfigRequest) (*ConfigResponse, error) {
	return &ConfigResponse{
		PluginName: req.PluginName,
		Data:       make(map[string]string),
	}, nil
}

func (s *GRPCServer) SetConfig(ctx context.Context, req *SetConfigRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *GRPCServer) HealthCheck(ctx context.Context, req *emptypb.Empty) (*HealthResponse, error) {
	return &HealthResponse{
		Status:  "healthy",
		Message: "Plugin service is running",
	}, nil
}

func (s *GRPCServer) Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go s.handleConnection(conn)
	}
}

func (s *GRPCServer) handleConnection(conn net.Conn) {
	fmt.Printf("gRPC connection from: %v\n", conn.RemoteAddr())
}

type GRPCClient struct {
	addr string
}

func NewGRPCClient(addr string) *GRPCClient {
	return &GRPCClient{
		addr: addr,
	}
}

func (c *GRPCClient) Register(ctx context.Context, req *RegisterRequest) (*RegisterResponse, error) {
	return &RegisterResponse{
		Success: true,
		Message: "Registered via client",
	}, nil
}

func (c *GRPCClient) Unregister(ctx context.Context, req *UnregisterRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (c *GRPCClient) GetInfo(ctx context.Context, req *GetInfoRequest) (*PluginInfo, error) {
	return &PluginInfo{}, nil
}

func (c *GRPCClient) ListPlugins(ctx context.Context) (*PluginList, error) {
	return &PluginList{}, nil
}

func (c *GRPCClient) GetConfig(ctx context.Context, req *GetConfigRequest) (*ConfigResponse, error) {
	return &ConfigResponse{}, nil
}

func (c *GRPCClient) SetConfig(ctx context.Context, req *SetConfigRequest) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (c *GRPCClient) HealthCheck(ctx context.Context) (*HealthResponse, error) {
	return &HealthResponse{
		Status:  "healthy",
		Message: "OK",
	}, nil
}

func (c *GRPCClient) Close() error {
	return nil
}
