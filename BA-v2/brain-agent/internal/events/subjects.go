package events

// This file defines the canonical subject names for all events in the Brain Agent system.
// Using constants prevents typos and makes subjects easier to manage.
// All constant names MUST start with a capital letter to be exported and visible to other packages.

const (
	// PVE Events
	PVEBackupStarted    = "pve.backup.started"
	PVEBackupSuccessful = "pve.backup.successful"
	PVEBackupFailed     = "pve.backup.failed"
	// [CRITICAL FIX] Using standard Go naming convention for exported constants.
	PVEVMStateChanged   = "pve.vm.state.changed" // Data: {"vmid": 100, "node": "pve", "status": "stopped"}

	// OpenWrt Events
	OpenWrtClientConnected    = "openwrt.client.connected"
	OpenWrtClientDisconnected = "openwrt.client.disconnected"

	// System Events
	SystemCriticalError = "system.error.critical" // Data: {"source_node": "pve", "message": "Disk space full"}
)
