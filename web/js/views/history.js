const HistoryView = {
    async render(el) {
        try {
            const history = await API.getHistory(90);

            if (!history || history.length === 0) {
                el.innerHTML = `
                    <h2 class="section-title">Scan History</h2>
                    <div class="empty-state">
                        <h3>No history yet</h3>
                        <p>Scan history will appear here as webhooks are received.</p>
                    </div>`;
                return;
            }

            el.innerHTML = `
                <h2 class="section-title">Scan History</h2>
                <div class="timeline">
                    ${history.reverse().map(h => `
                        <div class="timeline-item ${h.total_secrets > 0 ? 'has-secrets' : ''}">
                            <div class="timeline-time">${new Date(h.scan_time).toLocaleString()}</div>
                            <div class="timeline-host">${h.hostname || 'unknown'}</div>
                            <div class="timeline-stats">
                                <span>${h.total_secrets} secret(s)</span>
                                ${h.critical > 0 ? `<span class="badge badge-critical">${h.critical} critical</span>` : ''}
                                ${h.exposed > 0 ? `<span class="badge badge-exposed">${h.exposed} exposed</span>` : ''}
                                ${h.high > 0 ? `<span class="badge badge-high">${h.high} high</span>` : ''}
                            </div>
                        </div>
                    `).join('')}
                </div>
            `;
        } catch (err) {
            el.innerHTML = `<div class="empty-state"><h3>Error</h3><p>${err.message}</p></div>`;
        }
    }
};
