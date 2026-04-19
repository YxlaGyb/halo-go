package manager

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"openolah/internal/plugin"
)

const (
	MaxRestartCount      = 3
	StopTimeout          = 5 * time.Second
	ProcessCheckInterval = 1 * time.Second
)

type Process struct {
	Cmd     *exec.Cmd
	Plugin  *plugin.Plugin
	mu      sync.RWMutex
	stopped bool
}

type ProcessManager struct {
	processes map[string]*Process
	mu        sync.RWMutex
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

func NewProcessManager() *ProcessManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &ProcessManager{
		processes: make(map[string]*Process),
		ctx:       ctx,
		cancel:    cancel,
	}
}

func (pm *ProcessManager) Start(p *plugin.Plugin) error {
	pm.mu.Lock()
	defer pm.mu.Unlock()

	if _, exists := pm.processes[p.Metadata.Name]; exists {
		return fmt.Errorf("plugin %s process already exists", p.Metadata.Name)
	}

	entryPath := p.InstallPath + "/" + p.Metadata.Entry

	cmd := exec.CommandContext(pm.ctx, entryPath)
	cmd.Dir = p.InstallPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start plugin process: %w", err)
	}

	proc := &Process{
		Cmd:    cmd,
		Plugin: p,
	}

	pm.processes[p.Metadata.Name] = proc

	pm.wg.Add(1)
	go pm.monitorProcess(proc)

	return nil
}

func (pm *ProcessManager) monitorProcess(proc *Process) {
	defer pm.wg.Done()

	pluginName := proc.Plugin.Metadata.Name

	err := proc.Cmd.Wait()
	if err != nil {
		fmt.Printf("Plugin %s process exited with error: %v\n", pluginName, err)
	} else {
		fmt.Printf("Plugin %s process exited normally\n", pluginName)
	}

	pm.mu.Lock()
	proc.mu.Lock()
	proc.stopped = true
	proc.mu.Unlock()

	delete(pm.processes, pluginName)
	pm.mu.Unlock()

	pm.handlePluginCrash(proc.Plugin)
}

func (pm *ProcessManager) handlePluginCrash(p *plugin.Plugin) {
	if p.GetState() != plugin.StateRunning {
		return
	}

	if p.RestartCnt >= MaxRestartCount {
		fmt.Printf("Plugin %s exceeded max restart count, marking as failed\n", p.Metadata.Name)
		p.SetState(plugin.StateFailed)
		return
	}

	fmt.Printf("Attempting to restart plugin %s (attempt %d/%d)\n",
		p.Metadata.Name, p.RestartCnt+1, MaxRestartCount)

	time.Sleep(500 * time.Millisecond)

	if err := pm.Start(p); err != nil {
		fmt.Printf("Failed to restart plugin %s: %v\n", p.Metadata.Name, err)
		p.SetState(plugin.StateFailed)
	}
}

func (pm *ProcessManager) Stop(pluginName string) error {
	pm.mu.Lock()
	proc, exists := pm.processes[pluginName]
	pm.mu.Unlock()

	if !exists {
		return fmt.Errorf("plugin %s process not found", pluginName)
	}

	proc.mu.Lock()
	if proc.stopped {
		proc.mu.Unlock()
		return fmt.Errorf("plugin %s process already stopped", pluginName)
	}
	proc.mu.Unlock()

	if err := pm.sendStopSignal(proc); err != nil {
		return err
	}

	done := make(chan error, 1)
	go func() {
		done <- proc.Cmd.Wait()
	}()

	select {
	case <-done:
		return nil
	case <-time.After(StopTimeout):
		fmt.Printf("Force killing plugin %s after timeout\n", pluginName)
		return pm.forceKill(proc)
	}
}

func (pm *ProcessManager) sendStopSignal(proc *Process) error {
	if proc.Cmd.Process == nil {
		return fmt.Errorf("process not running")
	}

	if err := proc.Cmd.Process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("failed to send stop signal: %w", err)
	}

	return nil
}

func (pm *ProcessManager) forceKill(proc *Process) error {
	if proc.Cmd.Process == nil {
		return fmt.Errorf("process not running")
	}

	pgid, err := syscall.Getpgid(proc.Cmd.Process.Pid)
	if err != nil {
		return fmt.Errorf("failed to get process group: %w", err)
	}

	if err := syscall.Kill(-pgid, syscall.SIGKILL); err != nil {
		return fmt.Errorf("failed to force kill process: %w", err)
	}

	return nil
}

func (pm *ProcessManager) IsRunning(pluginName string) bool {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	proc, exists := pm.processes[pluginName]
	if !exists {
		return false
	}

	proc.mu.RLock()
	stopped := proc.stopped
	proc.mu.RUnlock()

	return !stopped && proc.Cmd.Process != nil
}

func (pm *ProcessManager) GetPID(pluginName string) (int, error) {
	pm.mu.RLock()
	defer pm.mu.RUnlock()

	proc, exists := pm.processes[pluginName]
	if !exists || proc.Cmd.Process == nil {
		return 0, fmt.Errorf("plugin process not found")
	}

	return proc.Cmd.Process.Pid, nil
}

func (pm *ProcessManager) StopAll() {
	pm.mu.Lock()
	pluginNames := make([]string, 0, len(pm.processes))
	for name := range pm.processes {
		pluginNames = append(pluginNames, name)
	}
	pm.mu.Unlock()

	for _, name := range pluginNames {
		if err := pm.Stop(name); err != nil {
			fmt.Printf("Error stopping plugin %s: %v\n", name, err)
		}
	}
}

func (pm *ProcessManager) Shutdown() {
	pm.cancel()
	pm.StopAll()
	pm.wg.Wait()
}

type PluginProcessManager struct {
	manager *ProcessManager
}

func NewPluginProcessManager() *PluginProcessManager {
	return &PluginProcessManager{
		manager: NewProcessManager(),
	}
}

func (ppm *PluginProcessManager) StartPlugin(p *plugin.Plugin) error {
	return ppm.manager.Start(p)
}

func (ppm *PluginProcessManager) StopPlugin(p *plugin.Plugin) error {
	return ppm.manager.Stop(p.Metadata.Name)
}

func (ppm *PluginProcessManager) GetProcessManager() *ProcessManager {
	return ppm.manager
}

func (ppm *PluginProcessManager) Shutdown() {
	ppm.manager.Shutdown()
}
