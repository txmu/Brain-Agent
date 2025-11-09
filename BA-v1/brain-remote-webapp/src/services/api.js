// A simple API wrapper
async function apiFetch(server, path, options = {}) {
    if (!server || !server.url || !server.token) {
        throw new Error("Server configuration is missing or invalid.");
    }

    const headers = {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${server.token}`,
        ...options.headers,
    };

    try {
        const response = await fetch(`${server.url}${path}`, { ...options, headers });
        if (!response.ok) {
            const errorData = await response.json().catch(() => ({ message: response.statusText }));
            throw new Error(`API Error: ${errorData.message || response.statusText}`);
        }
        return response.json();
    } catch (error) {
        console.error(`Failed to fetch ${path}:`, error);
        throw error; // Re-throw the error to be handled by the component
    }
}

// Export specific API functions
export const getSystemInfo = (server) => apiFetch(server, '/api/system-info');
export const getSystemMetrics = (server) => apiFetch(server, '/api/system-metrics');
export const getPveVms = (server) => apiFetch(server, '/api/pve/vms');
export const controlPveVm = (server, vmid, action) => apiFetch(server, `/api/pve/vms/${vmid}/${action}`, { method: 'POST' });
export const getPlaybooks = (server) => apiFetch(server, '/api/playbooks');
export const executePlaybook = (server, playbookId) => apiFetch(server, `/api/playbooks/${playbookId}/execute`, { method: 'POST' });
