const App = {
    currentView: null,

    init() {
        window.addEventListener('hashchange', () => this.route());
        this.checkHealth();
        this.route();
    },

    route() {
        const hash = location.hash || '#/';
        const parts = hash.slice(2).split('/');
        const view = parts[0] || 'dashboard';
        const param = parts[1] || null;

        document.querySelectorAll('.nav-link').forEach(l => {
            l.classList.toggle('active', l.dataset.view === view);
        });

        const content = document.getElementById('content');
        content.innerHTML = '<div class="loading">Loading...</div>';

        this.currentView = view;

        switch (view) {
            case 'dashboard': DashboardView.render(content); break;
            case 'scans': ScansView.render(content, param); break;
            case 'secrets': SecretsView.render(content); break;
            case 'agents': AgentsView.render(content); break;
            case 'history': HistoryView.render(content); break;
            default: DashboardView.render(content);
        }
    },

    async checkHealth() {
        const el = document.getElementById('status');
        try {
            const h = await API.get('/health');
            el.innerHTML = `<span class="status-dot ok"></span>Connected (${h.secrets} secrets)`;
        } catch {
            el.innerHTML = '<span class="status-dot err"></span>Disconnected';
        }
    }
};

document.addEventListener('DOMContentLoaded', () => App.init());
