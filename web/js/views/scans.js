const ScansView = {
    async render(el, scanId) {
        if (scanId) {
            return this.renderDetail(el, scanId);
        }

        try {
            const scans = await API.getScans(100);

            if (!scans || scans.length === 0) {
                el.innerHTML = `
                    <h2 class="section-title">Scans</h2>
                    <div class="empty-state">
                        <h3>No scans recorded</h3>
                        <p>Webhook data from ml-agent-scanner will appear here.</p>
                    </div>`;
                return;
            }

            el.innerHTML = `
                <h2 class="section-title">Scans</h2>
                <div class="table-container">
                    <table>
                        <thead>
                            <tr>
                                <th>ID</th>
                                <th>Time</th>
                                <th>Hostname</th>
                                <th>Platform</th>
                                <th>Agents</th>
                                <th>Secrets</th>
                                <th>Critical</th>
                                <th>Exposed</th>
                                <th></th>
                            </tr>
                        </thead>
                        <tbody>
                            ${scans.map(s => `
                                <tr>
                                    <td>${s.id}</td>
                                    <td>${new Date(s.scan_time).toLocaleString()}</td>
                                    <td>${s.hostname || '-'}</td>
                                    <td>${s.platform || '-'}</td>
                                    <td>${s.total_agents}</td>
                                    <td>${s.total_secrets}</td>
                                    <td>${s.critical_secrets ? `<span class="badge badge-critical">${s.critical_secrets}</span>` : '0'}</td>
                                    <td>${s.exposed_secrets ? `<span class="badge badge-exposed">${s.exposed_secrets}</span>` : '0'}</td>
                                    <td>
                                        <a href="#/scans/${s.id}" style="font-size:12px">View</a>
                                        <button onclick="ScansView.deleteScan(${s.id})" style="background:none;border:none;color:var(--critical);cursor:pointer;font-size:12px;margin-left:8px">Delete</button>
                                    </td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>
            `;
        } catch (err) {
            el.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`;
        }
    },

    async renderDetail(el, id) {
        try {
            const report = await API.getScan(id);

            el.innerHTML = `
                <div class="detail-panel">
                    <div class="detail-header">
                        <h2>${report.hostname} — ${report.platform}</h2>
                        <a href="#/scans" class="back-btn">Back to scans</a>
                    </div>
                    <div class="agent-meta">
                        <span>Scanned: ${new Date(report.scan_time).toLocaleString()}</span>
                    </div>
                    <div class="cards-grid" style="margin-top:16px">
                        <div class="card"><div class="card-label">Agents</div><div class="card-value">${report.summary.total_agents}</div></div>
                        <div class="card"><div class="card-label">Configs</div><div class="card-value">${report.summary.total_configs}</div></div>
                        <div class="card"><div class="card-label">MCP Servers</div><div class="card-value">${report.summary.total_mcp_servers}</div></div>
                        <div class="card"><div class="card-label">Secrets</div><div class="card-value">${report.summary.total_secrets}</div></div>
                    </div>
                </div>

                <div class="section">
                    <div class="section-title">Agents</div>
                    ${report.agents.map(a => `
                        <div class="agent-card">
                            <div class="agent-card-header">
                                <span class="agent-name">${a.name}</span>
                                <span class="type-badge type-${a.type}">${a.type}</span>
                            </div>
                            <div class="agent-meta">
                                <span>${a.configs.length} config(s)</span>
                                <span>${a.mcp_servers.length} MCP server(s)</span>
                                <span>${a.secrets ? a.secrets.length : 0} secret(s)</span>
                            </div>
                            ${a.configs.length ? `
                                <div class="agent-configs">
                                    ${a.configs.map(c => `
                                        <div class="config-item">
                                            <span class="config-path">${c.path}</span>
                                            <span class="badge badge-low">${c.format}</span>
                                            ${c.world_readable ? '<span class="permission-warn">WORLD-READABLE</span>' : ''}
                                        </div>
                                    `).join('')}
                                </div>
                            ` : ''}
                            ${a.mcp_servers.length ? `
                                <div class="mcp-table">
                                    <table>
                                        <thead><tr><th>Name</th><th>Transport</th><th>Command</th><th>URL</th></tr></thead>
                                        <tbody>
                                            ${a.mcp_servers.map(m => `
                                                <tr>
                                                    <td>${m.name}</td>
                                                    <td>${m.transport || '-'}</td>
                                                    <td style="font-family:monospace;font-size:11px">${m.command || '-'}</td>
                                                    <td style="font-family:monospace;font-size:11px">${m.url || '-'}</td>
                                                </tr>
                                            `).join('')}
                                        </tbody>
                                    </table>
                                </div>
                            ` : ''}
                            ${a.secrets && a.secrets.length ? `
                                <div style="margin-top:12px">
                                    <div style="font-size:12px;color:var(--critical);margin-bottom:6px">Detected secrets:</div>
                                    ${a.secrets.map(s => `
                                        <div class="config-item">
                                            <span class="badge badge-${s.severity}">${s.severity}</span>
                                            <span>${s.service} — ${s.type}</span>
                                            <span style="font-family:monospace;color:var(--text-muted)">${s.masked_value || ''}</span>
                                        </div>
                                    `).join('')}
                                </div>
                            ` : ''}
                        </div>
                    `).join('')}
                </div>
            `;
        } catch (err) {
            el.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`;
        }
    },

    async deleteScan(id) {
        if (!confirm('Delete this scan?')) return;
        await API.deleteScan(id);
        location.hash = '#/scans';
        App.route();
    }
};
