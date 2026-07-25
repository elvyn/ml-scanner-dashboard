const AgentsView = {
    async render(el) {
        try {
            const latest = await API.getLatestScan().catch(() => null);

            if (!latest || !latest.agents || latest.agents.length === 0) {
                el.innerHTML = `
                    <h2 class="section-title">Agents</h2>
                    <div class="empty-state">
                        <h3>No agents found</h3>
                        <p>Agent data appears here after a scan is ingested.</p>
                    </div>`;
                return;
            }

            el.innerHTML = `
                <h2 class="section-title">Agents — Latest Scan</h2>
                <div class="agent-meta" style="margin-bottom:16px">
                    <span>${latest.hostname}</span>
                    <span>${new Date(latest.scan_time).toLocaleString()}</span>
                </div>
                ${latest.agents.map(a => `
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
                            <div class="section-title" style="font-size:13px;margin-top:12px;margin-bottom:8px">Config Files</div>
                            <div class="agent-configs">
                                ${a.configs.map(c => `
                                    <div class="config-item">
                                        <span class="config-path">${c.path}</span>
                                        <span class="badge badge-low">${c.format}</span>
                                        ${c.world_readable ? '<span class="permission-warn">WORLD-READABLE</span>' : ''}
                                    </div>
                                `).join('')}
                            </div>
                        ` : '<div style="font-size:12px;color:var(--text-muted);margin-top:8px">No config files found</div>'}

                        ${a.mcp_servers.length ? `
                            <div class="section-title" style="font-size:13px;margin-top:16px;margin-bottom:8px">MCP Servers</div>
                            <div class="mcp-table">
                                <table>
                                    <thead><tr><th>Name</th><th>Transport</th><th>Command</th><th>URL</th><th>Env Vars</th></tr></thead>
                                    <tbody>
                                        ${a.mcp_servers.map(m => `
                                            <tr>
                                                <td>${m.name}</td>
                                                <td>${m.transport || '-'}</td>
                                                <td style="font-family:monospace;font-size:11px">${m.command || '-'}</td>
                                                <td style="font-family:monospace;font-size:11px">${m.url || '-'}</td>
                                                <td>
                                                    ${m.env_vars ? Object.entries(m.env_vars).map(([k,v]) =>
                                                        `<div class="env-grid"><span class="env-key">${k}</span><span class="env-val">${v}</span></div>`
                                                    ).join('') : '-'}
                                                </td>
                                            </tr>
                                        `).join('')}
                                    </tbody>
                                </table>
                            </div>
                        ` : ''}

                        ${a.secrets && a.secrets.length ? `
                            <div style="margin-top:16px">
                                <div class="section-title" style="font-size:13px;color:var(--critical);margin-bottom:8px">Detected Secrets</div>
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
            `;
        } catch (err) {
            el.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`;
        }
    }
};
