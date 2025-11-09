package service

import (
	"brain-agent/internal/config"
	"context"
	"crypto/tls"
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

// PVEService provides methods for interacting with the Proxmox VE API.
type PVEService struct {
	client *proxmox.Client
	logger *slog.Logger
}

// NewPVEService creates and configures a new PVEService instance.
func NewPVEService(cfg *config.PVEConfig, logger *slog.Logger) (*PVEService, error) {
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
		client: client,
		logger: logger,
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

// ControlVM performs an action (start, stop, shutdown, reboot) on a specific VM or Container.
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
			// [CRITICAL FIX] The signature for vm.Shutdown is (context.Context).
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
			// [CRITICAL FIX] The signature for container.Shutdown is (context.Context, bool, int).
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

	return fmt.Sprintf("Action '%s' completed successfully for %s %d.", action, vmType, vmid), nil
}
