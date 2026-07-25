const DashboardView = {
    async render(el) {
        try {
            const [stats, latest] = await Promise.all([
                API.getStats(),
                API.getLatestScan().catch(() => null)
            ]);

            const total = stats.critical_secrets + stats.high_secrets + stats.medium_secrets + stats.exposed_secrets;

            el.innerHTML = `
                <h2 class="section-title">Dashboard</h2>
                <div class="cards-grid">
                    <div class="card">
                        <div class="card-label">Total Scans</div>
                        <div class="card-value">${stats.total_scans}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">Total Secrets</div>
                        <div class="card-value">${stats.total_secrets}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">Critical</div>
                        <div class="card-value critical">${stats.critical_secrets}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">Exposed</div>
                        <div class="card-value exposed">${stats.exposed_secrets}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">High</div>
                        <div class="card-value high">${stats.high_secrets}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">Medium</div>
                        <div class="card-value medium">${stats.medium_secrets}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">Agents</div>
                        <div class="card-value">${stats.total_agents}</div>
                    </div>
                    <div class="card">
                        <div class="card-label">MCP Servers</div>
                        <div class="card-value">${stats.total_mcp_servers}</div>
                    </div>
                </div>

                ${total > 0 ? `
                <div class="section">
                    <div class="section-title">Severity Breakdown</div>
                    <div class="severity-bar">
                        ${stats.critical_secrets ? `<div class="seg seg-critical" style="flex:${stats.critical_secrets}"></div>` : ''}
                        ${stats.exposed_secrets ? `<div class="seg seg-exposed" style="flex:${stats.exposed_secrets}"></div>` : ''}
                        ${stats.high_secrets ? `<div class="seg seg-high" style="flex:${stats.high_secrets}"></div>` : ''}
                        ${stats.medium_secrets ? `<div class="seg seg-medium" style="flex:${stats.medium_secrets}"></div>` : ''}
                    </div>
                </div>
                ` : ''}

                ${stats.world_readable_files > 0 ? `
                <div class="section">
                    <div class="card" style="border-color: var(--exposed)">
                        <div class="card-label" style="color: var(--exposed)">Permission Warning</div>
                        <div class="card-value exposed">${stats.world_readable_files}</div>
                        <div style="font-size:12px;color:var(--text-secondary);margin-top:4px">
                            world-readable config files across all scans
                        </div>
                    </div>
                </div>
                ` : ''}

                ${latest ? `
                <div class="section">
                    <div class="section-title">Latest Scan</div>
                    <div class="card">
                        <div class="agent-meta">
                            <span>${latest.hostname}</span>
                            <span>${latest.platform}</span>
                            <span>${new Date(latest.scan_time).toLocaleString()}</span>
                        </div>
                        <div class="agent-meta">
                            <span>${latest.agents.length} agents</span>
                            <span>${latest.summary.total_configs} configs</span>
                            <span>${latest.summary.total_mcp_servers} MCP servers</span>
                            <span>${latest.summary.total_secrets} secrets</span>
                        </div>
                    </div>
                </div>
                ` : `
                <div class="empty-state">
                    <h3>No scans yet</h3>
                    <p>Configure ml-agent-scanner to send webhooks to this dashboard.</p>
                </div>
                `}
            `;
        } catch (err) {
            el.innerHTML = `<div class="empty-state"><h3>Error loading dashboard</h3><p>${err.message}</p></div>`;
        }
    }
};
