package service

import (
	"brain-agent/internal/config"
	"brain-agent/internal/events" // This import is correct
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/luthermonson/go-proxmox"
)

// PVEVM represents a simplified view of a Proxmox VM or Container.
type PVEVM struct {
	VMID   int    `json:"vmid"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Type   string `json:"type"`
	Node   string `json:"node"`
}

// PVEService now includes a reference to the EventBus.
type PVEService struct {
	client   *proxmox.Client
	logger   *slog.Logger
	eventBus *events.EventBus
}

// NewPVEService now accepts an EventBus instance.
func NewPVEService(cfg *config.PVEConfig, logger *slog.Logger, bus *events.EventBus) (*PVEService, error) {
	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: cfg.InsecureSkipVerify,
			},
		},
	}

	client := proxmox.NewClient(cfg.APIURL,
		proxmox.WithClient(httpClient),
		proxmox.WithAPIToken(cfg.APITokenID, cfg.APITokenSecret),
	)

	_, err := client.Version(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to connect or authenticate with Proxmox API: %w", err)
	}

	logger.Info("successfully connected to Proxmox VE API", "url", cfg.APIURL)

	return &PVEService{
		client:   client,
		logger:   logger,
		eventBus: bus, // Store the eventBus instance
	}, nil
}

// GetVMs retrieves a list of all VMs and Containers across all nodes.
func (s *PVEService) GetVMs(ctx context.Context) ([]PVEVM, error) {
	cluster, err := s.client.Cluster(ctx)
	if err != nil {
		return nil, fmt.Errorf("could not get PVE cluster object: %w", err)
	}

	resources, err := cluster.Resources(ctx, "vm")
	if err != nil {
		return nil, fmt.Errorf("could not get PVE cluster resources: %w", err)
	}

	var allVMs []PVEVM

	for _, res := range resources {
		if res.Type == "qemu" || res.Type == "lxc" {
			allVMs = append(allVMs, PVEVM{
				VMID:   int(res.VMID),
				Name:   res.Name,
				Status: res.Status,
				Type:   res.Type,
				Node:   res.Node,
			})
		}
	}

	return allVMs, nil
}

// findVMNode is a helper function to find which node a VM belongs to.
func (s *PVEService) findVMNode(ctx context.Context, vmid int) (nodeName, vmType string, err error) {
	vms, err := s.GetVMs(ctx)
	if err != nil {
		return "", "", err
	}
	for _, vm := range vms {
		if vm.VMID == vmid {
			return vm.Node, vm.Type, nil
		}
	}
	return "", "", fmt.Errorf("VM with ID %d not found in cluster", vmid)
}

// ControlVM is updated to publish an event on success.
func (s *PVEService) ControlVM(ctx context.Context, vmid int, action string) (string, error) {
	nodeName, vmType, err := s.findVMNode(ctx, vmid)
	if err != nil {
		return "", err
	}

	node, err := s.client.Node(ctx, nodeName)
	if err != nil {
		return "", fmt.Errorf("could not get node object '%s': %w", nodeName, err)
	}

	var task *proxmox.Task
	var taskErr error

	if vmType == "qemu" {
		vm, err := node.VirtualMachine(ctx, vmid)
		if err != nil {
			return "", fmt.Errorf("could not get VM object %d on node '%s': %w", vmid, nodeName, err)
		}
		switch action {
		case "start":
			task, taskErr = vm.Start(ctx)
		case "stop":
			task, taskErr = vm.Stop(ctx)
		case "shutdown":
			task, taskErr = vm.Shutdown(ctx)
		case "reboot":
			task, taskErr = vm.Reboot(ctx)
		default:
			return "", fmt.Errorf("invalid action '%s' for VM", action)
		}
	} else if vmType == "lxc" {
		container, err := node.Container(ctx, vmid)
		if err != nil {
			return "", fmt.Errorf("could not get container object %d on node '%s': %w", vmid, nodeName, err)
		}
		switch action {
		case "start":
			task, taskErr = container.Start(ctx)
		case "stop":
			task, taskErr = container.Stop(ctx)
		case "shutdown":
			task, taskErr = container.Shutdown(ctx, false, 60)
		case "reboot":
			task, taskErr = container.Reboot(ctx)
		default:
			return "", fmt.Errorf("invalid action '%s' for container", action)
		}
	} else {
		return "", fmt.Errorf("unsupported vm type '%s' for action", vmType)
	}

	if taskErr != nil {
		return "", fmt.Errorf("failed to initiate '%s' action for %s %d: %w", action, vmType, vmid, taskErr)
	}

	if err := task.WaitFor(ctx, 4); err != nil {
		return "", fmt.Errorf("error waiting for task completion for %s %d: %w", vmType, vmid, err)
	}

	s.logger.Info("successfully performed action", "type", vmType, "vmid", vmid, "action", action, "task_id", task.UPID)

	// --- Publish Event ---
	if s.eventBus != nil {
		var finalStatus string
		switch action {
		case "start", "reboot":
			finalStatus = "running"
		case "stop", "shutdown":
			finalStatus = "stopped"
		default:
			finalStatus = "unknown"
		}
		
		eventData := map[string]interface{}{
			"vmid":   vmid,
			"node":   nodeName,
			"status": finalStatus,
			"action": action,
		}
		payload, _ := json.Marshal(eventData)
		// [CRITICAL FIX] This call now correctly references the exported constant.
		if err := s.eventBus.Publish(events.PVEVMStateChanged, payload); err != nil {
			s.logger.Warn("failed to publish PVEVMStateChanged event", "error", err)
		}
	}

	return fmt.Sprintf("Action '%s' completed successfully for %s %d.", action, vmType, vmid), nil
}
