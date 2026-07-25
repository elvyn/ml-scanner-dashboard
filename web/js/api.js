const API = {
    async get(path) {
        const res = await fetch(path);
        if (!res.ok) throw new Error(`API error: ${res.status}`);
        return res.json();
    },

    async post(path, data) {
        const res = await fetch(path, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        if (!res.ok) throw new Error(`API error: ${res.status}`);
        return res.json();
    },

    async del(path) {
        const res = await fetch(path, { method: 'DELETE' });
        if (!res.ok) throw new Error(`API error: ${res.status}`);
        return res.json();
    },

    getStats: () => API.get('/api/stats'),
    getScans: (limit = 50, offset = 0) => API.get(`/api/scans?limit=${limit}&offset=${offset}`),
    getScan: (id) => API.get(`/api/scans/${id}`),
    getLatestScan: () => API.get('/api/scans/latest'),
    deleteScan: (id) => API.del(`/api/scans/${id}`),
    getSecrets: (params = {}) => {
        const q = new URLSearchParams();
        if (params.severity) q.set('severity', params.severity);
        if (params.service) q.set('service', params.service);
        if (params.agent) q.set('agent', params.agent);
        if (params.scan_id) q.set('scan_id', params.scan_id);
        if (params.limit) q.set('limit', params.limit);
        if (params.offset) q.set('offset', params.offset);
        return API.get(`/api/secrets?${q}`);
    },
    getHistory: (days = 30) => API.get(`/api/history?days=${days}`),
    getFilters: (col) => API.get(`/api/filters/${col}`),
};
