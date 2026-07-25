const SecretsView = {
    async render(el) {
        try {
            const [services, agents] = await Promise.all([
                API.getFilters('service'),
                API.getFilters('agent_name')
            ]);

            el.innerHTML = `
                <h2 class="section-title">Secrets</h2>
                <div class="filters-bar">
                    <select id="filter-severity">
                        <option value="">All severities</option>
                        <option value="exposed">Exposed</option>
                        <option value="critical">Critical</option>
                        <option value="high">High</option>
                        <option value="medium">Medium</option>
                        <option value="low">Low</option>
                    </select>
                    <select id="filter-service">
                        <option value="">All services</option>
                        ${services.map(s => `<option value="${s}">${s}</option>`).join('')}
                    </select>
                    <select id="filter-agent">
                        <option value="">All agents</option>
                        ${agents.map(a => `<option value="${a}">${a}</option>`).join('')}
                    </select>
                    <input type="text" id="filter-search" placeholder="Search...">
                </div>
                <div id="secrets-table"></div>
            `;

            const loadSecrets = () => this.loadTable(
                document.getElementById('filter-severity').value,
                document.getElementById('filter-service').value,
                document.getElementById('filter-agent').value
            );

            document.getElementById('filter-severity').addEventListener('change', loadSecrets);
            document.getElementById('filter-service').addEventListener('change', loadSecrets);
            document.getElementById('filter-agent').addEventListener('change', loadSecrets);

            let searchTimeout;
            document.getElementById('filter-search').addEventListener('input', (e) => {
                clearTimeout(searchTimeout);
                searchTimeout = setTimeout(() => this.searchTable(e.target.value), 300);
            });

            this.loadTable();
        } catch (err) {
            el.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`;
        }
    },

    async loadTable(severity, service, agent) {
        const tableEl = document.getElementById('secrets-table');
        if (!tableEl) return;

        try {
            const secrets = await API.getSecrets({ severity, service, agent, limit: 200 });

            if (!secrets || secrets.length === 0) {
                tableEl.innerHTML = '<div class="empty-state"><h3>No secrets found</h3></div>';
                return;
            }

            tableEl.innerHTML = `
                <div class="table-container">
                    <table>
                        <thead>
                            <tr>
                                <th>Severity</th>
                                <th>Service</th>
                                <th>Type</th>
                                <th>Agent</th>
                                <th>Location</th>
                                <th>Value</th>
                                <th>Scan</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${secrets.map(s => `
                                <tr>
                                    <td><span class="badge badge-${s.severity}">${s.severity}</span></td>
                                    <td>${s.service || '-'}</td>
                                    <td>${s.type || '-'}</td>
                                    <td>${s.agent_name || '-'}</td>
                                    <td style="font-size:11px;max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${s.location}">${s.location || '-'}</td>
                                    <td style="font-family:monospace;font-size:11px">${s.masked_value || '-'}</td>
                                    <td><a href="#/scans/${s.scan_id}" style="font-size:11px">#${s.scan_id}</a></td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>
            `;
        } catch (err) {
            tableEl.innerHTML = `<div class="empty-state"><p>Error: ${err.message}</p></div>`;
        }
    },

    async searchTable(query) {
        const tableEl = document.getElementById('secrets-table');
        if (!tableEl) return;
        if (!query) return this.loadTable();

        try {
            const secrets = await API.getSecrets({ limit: 500 });
            const q = query.toLowerCase();
            const filtered = secrets.filter(s =>
                (s.service && s.service.toLowerCase().includes(q)) ||
                (s.type && s.type.toLowerCase().includes(q)) ||
                (s.agent_name && s.agent_name.toLowerCase().includes(q)) ||
                (s.location && s.location.toLowerCase().includes(q)) ||
                (s.masked_value && s.masked_value.toLowerCase().includes(q))
            );

            if (filtered.length === 0) {
                tableEl.innerHTML = '<div class="empty-state"><h3>No matching secrets</h3></div>';
                return;
            }

            tableEl.innerHTML = `
                <div class="table-container">
                    <table>
                        <thead>
                            <tr>
                                <th>Severity</th>
                                <th>Service</th>
                                <th>Type</th>
                                <th>Agent</th>
                                <th>Location</th>
                                <th>Value</th>
                                <th>Scan</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${filtered.map(s => `
                                <tr>
                                    <td><span class="badge badge-${s.severity}">${s.severity}</span></td>
                                    <td>${s.service || '-'}</td>
                                    <td>${s.type || '-'}</td>
                                    <td>${s.agent_name || '-'}</td>
                                    <td style="font-size:11px;max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${s.location}">${s.location || '-'}</td>
                                    <td style="font-family:monospace;font-size:11px">${s.masked_value || '-'}</td>
                                    <td><a href="#/scans/${s.scan_id}" style="font-size:11px">#${s.scan_id}</a></td>
                                </tr>
                            `).join('')}
                        </tbody>
                    </table>
                </div>
            `;
        } catch (err) {
            tableEl.innerHTML = `<div class="empty-state"><p>Error: ${err.message}</p></div>`;
        }
    }
};
