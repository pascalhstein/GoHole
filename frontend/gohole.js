// gohole.js

// Global Variables
let currentDomainOffset = 0;
let currentDomainLimit = 100;
let currentCustomDomainOffset = 0;
let currentCustomDomainLimit = 100;
let currentSourceOffset = 0;
let currentSourceLimit = 100;
let currentHistoryOffset = 0;
let currentHistoryLimit = 100;
let currentSystemLogsOffset = 0;
let currentSystemLogsLimit = 100;
let currentWhitelistDomainOffset = 0;
let currentWhitelistDomainLimit = 100;

// Alert-System
class AlertManager {
    static show(message, type = 'success') {
        const alertContainer = document.getElementById('alert-container');
        if (!alertContainer) {
            // Create alert container if it doesn't exist
            const container = document.createElement('div');
            container.id = 'alert-container';
            container.style.cssText = `
                position: fixed;
                top: 20px;
                right: 20px;
                z-index: 9999;
                max-width: 400px;
            `;
            document.body.appendChild(container);
        }

        const alertId = 'alert-' + Date.now();
        const alertHTML = `
            <div id="${alertId}" class="alert alert-${type}">
                <i class="fas ${type === 'success' ? 'fa-check-circle' : 'fa-exclamation-circle'}"></i>
                <span>${message}</span>
                <button class="alert-close" onclick="document.getElementById('${alertId}').remove()">
                    <i class="fas fa-times"></i>
                </button>
            </div>
        `;

        document.getElementById('alert-container').insertAdjacentHTML('afterbegin', alertHTML);

        setTimeout(() => {
            const alert = document.getElementById(alertId);
            if (alert) alert.remove();
        }, 5000);
    }
}

// Initialisierung
document.addEventListener('DOMContentLoaded', function() {
    function updateTime() {
        const now = new Date();
        const timeElement = document.getElementById('update-time');
        if (timeElement) {
            timeElement.textContent = now.toLocaleTimeString([], {hour: '2-digit', minute:'2-digit'});
        }
    }
    
    setInterval(updateTime, 1000);
    updateTime();

    // Tab switching
    document.querySelectorAll(".nav-btn").forEach(btn => {
        btn.onclick = () => {
            document.querySelectorAll(".nav-btn").forEach(x => x.classList.remove("active"));
            btn.classList.add("active");
            document.querySelectorAll(".content-section").forEach(sec => sec.classList.remove("active"));
            document.getElementById(btn.dataset.tab).classList.add("active");
        };
    });

    // Logout
    const logoutBtn = document.getElementById('logoutBtn');
    if (logoutBtn) {
        logoutBtn.addEventListener('click', function() {
            localStorage.removeItem('gohole_session');
            localStorage.removeItem('gohole_user');
            window.location.href = 'login.html';
        });
    }

    // Accordion für Docs
    document.querySelectorAll('.docs-accordion-header').forEach(header => {
        header.addEventListener('click', () => {
            const body = header.nextElementSibling;
            const active = header.classList.toggle('active');
            body.classList.toggle('active', active);
            if(active){
                body.style.maxHeight = body.scrollHeight + "px";
            } else {
                body.style.maxHeight = 0;
            }
        });
    });

    document.querySelectorAll('input[type="text"], input[type="password"]').forEach(input => {
        input.addEventListener('keypress', function(e) {
            if (e.key === 'Enter') {
                // Finde den nächsten Button im gleichen Formular
                const form = this.closest('.add-form') || this.closest('.input-group');
                if (form) {
                    const btn = form.querySelector('.btn-primary');
                    if (btn && !btn.disabled) {
                        btn.click();
                    }
                }
            }
        });
    });

    loadAllData();
});

async function loadAllData() {
    try {
        await Promise.all([
            loadDomains(),
            loadCustomDomains(),
            loadWhitelistDomains(),
            loadSources(),
            loadUsers(),
            loadDashboard(),
            loadTotalDomains(),
            loadSettings(),
            loadReports(),
            loadSystemLogs(),
            loadSystemInfo(),
            loadLiveReports()
        ]);
        AlertManager.show('Dashboard erfolgreich geladen', 'success');
    } catch (error) {
        console.error('Fehler beim Laden der Daten:', error);
        AlertManager.show('Fehler beim Laden der Daten', 'error');
    }
}

//#region Domains Management
async function loadDomains() {
    try {
        const res = await fetch(`/api/admin/blocklist/domains?offset=${currentDomainOffset}&limit=${currentDomainLimit}`);
        const result = await res.json();

        const tbody = document.getElementById("domainsTable");
        tbody.innerHTML = result.data.map(d => `
            <tr>
                <td><i class="fas fa-link"></i> ${d.Domain}</td>
                <td><span class="status-badge active">Blocked</span></td>
                <td>${d.Source}</td>
            </tr>`).join("");

        document.getElementById("domain-count").textContent = `Total: ${result.total || result.data.length}`;
        document.getElementById("domain-page-info").textContent = `Showing ${result.offset + 1} – ${result.offset + result.data.length}`;

    } catch (e) {
        console.error("Failed to load domains:", e);
        AlertManager.show('Fehler beim Laden der Domains', 'error');
    }
}

function loadNextDomainPage() {
    currentDomainOffset += currentDomainLimit;
    loadDomains();
}

function loadPreviousDomainPage() {
    currentDomainOffset = Math.max(0, currentDomainOffset - currentDomainLimit);
    loadDomains();
}

async function loadCustomDomains() {
    try {
        const res = await fetch(`/api/admin/blocklist/custom-domains?offset=${currentCustomDomainOffset}&limit=${currentCustomDomainLimit}`);
        const result = await res.json();

        const tbody = document.getElementById("customDomainsTable");
        tbody.innerHTML = result.data.map(d => `
            <tr>
                <td><i class="fas fa-link"></i> ${d}</td>
                <td><span class="status-badge active">Blocked</span></td>
                <td>
                    <button class='btn btn-sm btn-danger' onclick="deleteDomain('${d}')">
                        <i class="fas fa-trash"></i> Delete
                    </button>
                </td>
            </tr>`).join("");

        document.getElementById("customdomain-count").textContent = `Total: ${result.total || result.data.length}`;
        document.getElementById("customdomain-page-info").textContent = `Showing ${result.offset + 1} – ${result.offset + result.data.length}`;

    } catch (e) {
        console.error("Failed to load custom domains:", e);
        AlertManager.show('Fehler beim Laden der benutzerdefinierten Domains', 'error');
    }
}

function loadNextCustomDomainPage() {
    currentCustomDomainOffset += currentCustomDomainLimit;
    loadCustomDomains();
}

function loadPreviousCustomDomainPage() {
    currentCustomDomainOffset = Math.max(0, currentCustomDomainOffset - currentCustomDomainLimit);
    loadCustomDomains();
}

async function addDomain() {
    const domain = document.getElementById('newDomain').value.trim();
    if (!domain) {
        AlertManager.show('Bitte geben Sie eine Domain ein', 'error');
        return;
    }

    try {
        const response = await fetch("/api/admin/blocklist/custom-domains", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({domain: domain})
        });

        if (!response.ok) throw new Error('Failed to add domain');

        document.getElementById('newDomain').value = "";
        await loadCustomDomains();
        AlertManager.show(`Domain "${domain}" erfolgreich hinzugefügt`, 'success');
    } catch (e) {
        console.error("Failed to add domain:", e);
        AlertManager.show('Fehler beim Hinzufügen der Domain', 'error');
    }
}

async function deleteDomain(domain) {
    if (!confirm(`Domain "${domain}" wirklich löschen?`)) return;

    try {
        const response = await fetch(`/api/admin/blocklist/custom-domains?domain=${encodeURIComponent(domain)}`, {
            method: "DELETE"
        });

        if (!response.ok) throw new Error('Failed to delete domain');

        await loadCustomDomains();
        AlertManager.show(`Domain "${domain}" erfolgreich gelöscht`, 'success');
    } catch (e) {
        console.error("Failed to delete domain:", e);
        AlertManager.show('Fehler beim Löschen der Domain', 'error');
    }
}
//#endregion

//#region Sources Management
async function loadSources() {
    try {
        const res = await fetch(`/api/admin/blocklist/sources?offset=${currentSourceOffset}&limit=${currentSourceLimit}`);
        const result = await res.json();
        
        const tbody = document.getElementById("sourcesTable");
        tbody.innerHTML = result.data.map((s, index) => `
            <tr>
                <td><i class="fas fa-external-link-alt"></i> <a href="${s}" target="_blank">${s}</a></td>
                <td>
                    <button class='btn btn-sm btn-danger' onclick="deleteSource('${s}', ${index})">
                        <i class="fas fa-trash"></i> Delete
                    </button>
                </td>
            </tr>`).join("");

        document.getElementById("source-count").textContent = `Total: ${result.total || result.data.length}`;
        document.getElementById("source-page-info").textContent = `Showing ${result.offset + 1} – ${result.offset + result.data.length}`;
    } catch (e) {
        console.error("Failed to load sources:", e);
        AlertManager.show('Fehler beim Laden der Quellen', 'error');
    }
}

function loadNextSourcePage() {
    currentSourceOffset += currentSourceLimit;
    loadSources();
}

function loadPreviousSourcePage() {
    currentSourceOffset = Math.max(0, currentSourceOffset - currentSourceLimit);
    loadSources();
}

async function addSource() {
    const url = document.getElementById('newSource').value.trim();
    if (!url) {
        AlertManager.show('Bitte geben Sie eine URL ein', 'error');
        return;
    }

    try {
        const response = await fetch("/api/admin/blocklist/sources", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({url: url})
        });

        if (!response.ok) throw new Error('Failed to add source');

        document.getElementById('newSource').value = "";
        await loadSources();
        AlertManager.show(`Quelle "${url}" erfolgreich hinzugefügt`, 'success');
    } catch (e) {
        console.error("Failed to add source:", e);
        AlertManager.show('Fehler beim Hinzufügen der Quelle', 'error');
    }
}

async function deleteSource(url, index) {
    if (!confirm(`Quelle "${url}" wirklich löschen?`)) return;

    try {
        const response = await fetch(`/api/admin/blocklist/sources/${index}`, {
            method: "DELETE"
        });

        if (!response.ok) throw new Error('Failed to delete source');

        await loadSources();
        AlertManager.show(`Quelle "${url}" erfolgreich gelöscht`, 'success');
    } catch (e) {
        console.error("Failed to delete source:", e);
        AlertManager.show('Fehler beim Löschen der Quelle', 'error');
    }
}
//#endregion

//#region User Management
async function loadUsers() {
    try {
        const res = await fetch("/api/admin/users");
        const users = await res.json();
        
        const tbody = document.getElementById("usersTable");
        tbody.innerHTML = users.map(u => `
            <tr>
                <td><i class="fas fa-user"></i> ${u}</td>
                <td>
                    <button class='btn btn-sm btn-danger' onclick="deleteUser('${u}')">
                        <i class="fas fa-trash"></i> Delete
                    </button>
                </td>
            </tr>`).join("");
        
        document.getElementById("user-count").textContent = users.length;
    } catch (e) {
        console.error("Failed to load users:", e);
        AlertManager.show('Fehler beim Laden der Benutzer', 'error');
    }
}

async function addUser() {
    const username = document.getElementById('newUsername').value.trim();
    const password = document.getElementById('newPassword').value.trim();
    
    if (!username || !password) {
        AlertManager.show('Bitte geben Sie Benutzername und Passwort ein', 'error');
        return;
    }

    try {
        const response = await fetch("/api/admin/users", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({username: username, password: password})
        });

        if (!response.ok) throw new Error('Failed to add user');

        document.getElementById('newUsername').value = "";
        document.getElementById('newPassword').value = "";
        await loadUsers();
        AlertManager.show(`Benutzer "${username}" erfolgreich erstellt`, 'success');
    } catch (e) {
        console.error("Failed to add user:", e);
        AlertManager.show('Fehler beim Erstellen des Benutzers', 'error');
    }
}

async function deleteUser(username) {
    if (!confirm(`Benutzer "${username}" wirklich löschen?`)) return;

    try {
        const response = await fetch(`/api/admin/users/${encodeURIComponent(username)}`, {
            method: "DELETE"
        });

        if (!response.ok) throw new Error('Failed to delete user');

        await loadUsers();
        AlertManager.show(`Benutzer "${username}" erfolgreich gelöscht`, 'success');
    } catch (e) {
        console.error("Failed to delete user:", e);
        AlertManager.show('Fehler beim Löschen des Benutzers', 'error');
    }
}
//#endregion

//#region Whitelist Management
async function loadWhitelistDomains() {
    try {
        const res = await fetch(`/api/admin/whitelist/domains?offset=${currentWhitelistDomainOffset}&limit=${currentWhitelistDomainLimit}`);
        const result = await res.json();

        const tbody = document.getElementById("whitelistDomainsTable");
        tbody.innerHTML = result.data.map(d => `
            <tr>
                <td><i class="fas fa-link"></i> ${d}</td>
                <td><span class="status-badge allowed">Allowed</span></td>
                <td>
                    <button class='btn btn-sm btn-danger' onclick="deleteWhitelistDomain('${d}')">
                        <i class="fas fa-trash"></i> Delete
                    </button>
                </td>
            </tr>`).join("");

        document.getElementById("whitelistDomain-count").textContent = `Total: ${result.total || result.data.length}`;
        document.getElementById("whitelistDomain-page-info").textContent = `Showing ${result.offset + 1} – ${result.offset + result.data.length}`;

    } catch (e) {
        console.error("Failed to load whitelist domains:", e);
        AlertManager.show('Fehler beim Laden der Whitelist-Domains', 'error');
    }
}

function loadNextWhitelistDomainPage() {
    currentWhitelistDomainOffset += currentWhitelistDomainLimit;
    loadWhitelistDomains();
}

function loadPreviousWhitelistDomainPage() {
    currentWhitelistDomainOffset = Math.max(0, currentWhitelistDomainOffset - currentWhitelistDomainLimit);
    loadWhitelistDomains();
}

async function addWhitelistDomain() {
    const domain = document.getElementById('newWhitelistDomain').value.trim();
    if (!domain) {
        AlertManager.show('Bitte geben Sie eine Domain ein', 'error');
        return;
    }

    try {
        const response = await fetch("/api/admin/whitelist/domains", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({domain: domain})
        });

        if (!response.ok) throw new Error('Failed to add whitelist domain');

        document.getElementById('newWhitelistDomain').value = "";
        await loadWhitelistDomains();
        AlertManager.show(`Domain "${domain}" zur Whitelist hinzugefügt`, 'success');
    } catch (e) {
        console.error("Failed to add whitelist domain:", e);
        AlertManager.show('Fehler beim Hinzufügen zur Whitelist', 'error');
    }
}

async function deleteWhitelistDomain(domain) {
    if (!confirm(`Domain "${domain}" wirklich aus der Whitelist entfernen?`)) return;

    try {
        const response = await fetch(`/api/admin/whitelist/domains?domain=${encodeURIComponent(domain)}`, {
            method: "DELETE"
        });

        if (!response.ok) throw new Error('Failed to delete whitelist domain');

        await loadWhitelistDomains();
        AlertManager.show(`Domain "${domain}" aus Whitelist entfernt`, 'success');
    } catch (e) {
        console.error("Failed to delete whitelist domain:", e);
        AlertManager.show('Fehler beim Entfernen aus der Whitelist', 'error');
    }
}
//#endregion

//#region Reports & Dashboard
async function loadReports() {
    const startInput = document.getElementById('reportStart').value;
    const endInput = document.getElementById('reportEnd').value;
    const filter = document.getElementById('reportFilter').value;

    let startISO, endISO;

    if (startInput === "") {
        const today = new Date();
        today.setHours(0, 0, 0, 0);
        startISO = today.toISOString();
    } else {
        startISO = new Date(startInput).toISOString();
    }

    if (endInput === "") {
        endISO = new Date().toISOString();
    } else {
        endISO = new Date(endInput).toISOString();
    }

    try {
        const url = `/api/admin/reports/history?start=${encodeURIComponent(startISO)}&end=${encodeURIComponent(endISO)}` +
                    (filter ? `&filter=${filter}` : "") + 
                    `&offset=${currentHistoryOffset}&limit=${currentHistoryLimit}`;

        const res = await fetch(url);
        const result = await res.json();

        const tbody = document.getElementById("reportsTable");
        
        if (!Array.isArray(result.data) || result.data.length === 0) {
            tbody.innerHTML = `<tr><td colspan="6" class="text-center">No reports found for selected period</td></tr>`;
        } else {
            tbody.innerHTML = result.data.map(r => `
                <tr>
                    <td>${new Date(r.Timestamp).toLocaleString()}</td>
                    <td>${r.Domain}</td>
                    <td>${r.QType}</td>
                    <td><span class="status-badge ${r.Blocked ? 'blocked' : 'allowed'}">
                        ${r.Blocked ? 'Blocked' : 'Allowed'}
                    </span></td>
                    <td>${r.ClientIP}</td>
                    <td>${r.Type}</td>
                </tr>
            `).join("");
        }
        if (!Array.isArray(result.data) || result.data.length === 0) {
            document.getElementById("history-count").textContent = `Total: 0`;
            document.getElementById("history-page-info").textContent = `Showing 0`;
        } else {
            document.getElementById("history-count").textContent = `Total: ${result.total || result.data.length}`;
            document.getElementById("history-page-info").textContent = `Showing ${result.offset + 1} – ${result.offset + result.data.length}`;
        }
        
    } catch (e) {
        console.error("Failed to load reports:", e);
        AlertManager.show('Fehler beim Laden der Reports', 'error');
    }
}

function loadNextHistoryPage() {
    currentHistoryOffset += currentHistoryLimit;
    loadReports();
}

function loadPreviousHistoryPage() {
    currentHistoryOffset = Math.max(0, currentHistoryOffset - currentHistoryLimit);
    loadReports();
}

async function loadDashboard() {
    try {
        const res = await fetch("/api/admin/reports/summary");
        const data = await res.json();

        const mostBlocked = data.mostBlocked || [];
        const ctx1 = document.getElementById('mostBlockedChart');
        if (ctx1) {
            new Chart(ctx1.getContext('2d'), {
                type: 'bar',
                data: {
                    labels: mostBlocked.map(d => d.domain),
                    datasets: [{
                        label: 'Blocked Count',
                        data: mostBlocked.map(d => d.count),
                        backgroundColor: 'rgba(255, 99, 132, 0.6)',
                    }]
                },
                options: {
                    responsive: true,
                    plugins: { legend: { display: false } }
                }
            });
        }

        const totalBlocked = data.totalBlocked || 0;
        const totalAllowed = data.totalAllowed || 0;
        const ctx2 = document.getElementById('blockedAllowedChart');
        if (ctx2) {
            new Chart(ctx2.getContext('2d'), {
                type: 'doughnut',
                data: {
                    labels: ['Blocked', 'Allowed'],
                    datasets: [{
                        data: [totalBlocked, totalAllowed],
                        backgroundColor: ['rgba(255, 99, 132, 0.6)', 'rgba(54, 162, 235, 0.6)'],
                    }]
                },
                options: { responsive: true }
            });
        }

        const topClients = data.topClients || [];
        const ctx3 = document.getElementById('topClients');
        if (ctx3) {
            new Chart(ctx3.getContext('2d'), {
                type: 'bar',
                data: {
                    labels: topClients.map(d => d.client),
                    datasets: [{
                        label: 'Requests',
                        data: topClients.map(d => d.count),
                        backgroundColor: 'rgba(54, 162, 235, 0.6)',
                    }]
                },
                options: {
                    responsive: true,
                    plugins: { legend: { display: false } }
                }
            });
        }
    } catch (e) {
        console.error("Failed to load dashboard data:", e);
    }
}

async function loadLiveReports() {
    try {
        const res = await fetch("/api/admin/reports/live?limit=100");
        const items = await res.json();

        const box = document.getElementById("liveReportsBox");
        if (box) {
            box.innerHTML = items
                .reverse()
                .map(r => `[${new Date(r.Timestamp).toLocaleTimeString()}] ` +
                         (r.Blocked ? "[BLOCKED]" : "[ALLOWED]") +
                         ` [${r.Type}] ${r.Domain} (${r.QType}) - ${r.ClientIP}`)
                .join("\n");

            box.scrollTop = box.scrollHeight;
        }
    } catch (e) {
        console.error("Failed to load live reports:", e);
    }
}

async function loadTotalDomains() {
    try {
        const res = await fetch("/api/admin/blocklist/domains/count");
        const count = await res.text();
        const countElement = document.getElementById("totalDomainsCount");
        if (countElement) {
            countElement.textContent = count + " domains";
        }
    } catch (e) {
        console.error("Failed to load total domains count:", e);
        const countElement = document.getElementById("totalDomainsCount");
        if (countElement) {
            countElement.textContent = "Error loading count";
        }
    }
}
//#endregion

//#region System Functions
async function loadSystemInfo() {
    try {
        const res = await fetch("/api/admin/system/status");
        const info = await res.json();

        document.getElementById("sys-cpu").textContent = info.cpu_percent?.toFixed(1) || '--';
        document.getElementById("sys-ram").textContent = 
            info.mem_used && info.mem_total ? 
            `${(info.mem_used/1024/1024).toFixed(0)}MB / ${(info.mem_total/1024/1024).toFixed(0)}MB` : '--';

        document.getElementById("sys-goheap").textContent = 
            info.go_heap ? `${(info.go_heap/1024/1024).toFixed(1)} MB` : '--';

        document.getElementById("sys-uptime").textContent = info.uptime || '--';
        document.getElementById("db-path").textContent = info.db_path || '--';
        document.getElementById("db-size").textContent = info.size_mb ? info.size_mb + "MB" : '--';
        document.getElementById("db-lastWrite").textContent = info.db_lastwrite || '--';
    } catch (e) {
        console.error("Failed to load system info:", e);
    }
}

async function loadSystemLogs() {
    try {
        const res = await fetch(`/api/admin/system/messages?offset=${currentSystemLogsOffset}&limit=${currentSystemLogsLimit}`);
        const result = await res.json();
        
        const tbody = document.getElementById("systemLogsTable");
        tbody.innerHTML = result.data.map(s => `
            <tr>
                <td>${new Date(s.Timestamp).toLocaleString()}</td>
                <td><span class="log-level log-level-${s.Level?.toLowerCase()}">${s.Level}</span></td>
                <td>${s.Message}</td>
            </tr>`).join("");

        document.getElementById("systemLogs-count").textContent = `Total: ${result.total || result.data.length}`;
        document.getElementById("systemLogs-page-info").textContent = `Showing ${result.offset + 1} – ${result.offset + result.data.length}`;
    } catch (e) {
        console.error("Failed to load system logs:", e);
        AlertManager.show('Fehler beim Laden der System-Logs', 'error');
    }
}

function loadNextSystemLogsPage() {
    currentSystemLogsOffset += currentSystemLogsLimit;
    loadSystemLogs();
}

function loadPreviousSystemLogsPage() {
    currentSystemLogsOffset = Math.max(0, currentSystemLogsOffset - currentSystemLogsLimit);
    loadSystemLogs();
}

async function reloadBlocklist() {
    const btn = event?.target || document.querySelector('button[onclick*="reloadBlocklist"]');
    const originalText = btn.innerHTML;
    
    btn.disabled = true;
    btn.innerHTML = '<i class="fas fa-spinner fa-spin"></i> Loading...';
    
    try {
        const res = await fetch("/api/admin/blocklist/reload", {
            method: "POST"
        });
        
        if (!res.ok) throw new Error('Failed to reload blocklists');
        
        const data = await res.json();
        
        await loadTotalDomains();
        await loadDomains();
        
        AlertManager.show(`Blocklists erfolgreich neu geladen (${data.domains || 0} Domains)`, 'success');
    } catch (e) {
        console.error(e);
        AlertManager.show('Fehler beim Neuladen der Blocklists', 'error');
    } finally {
        btn.disabled = false;
        btn.innerHTML = originalText;
    }
}
//#endregion

//#region Domain Check
async function checkDomainAccess() {
    const domainInput = document.getElementById("domainCheck");
    const domain = domainInput?.value.trim();
    
    if (!domain) {
        AlertManager.show('Bitte geben Sie eine Domain ein', 'error');
        return;
    }

    try {
        const res = await fetch(`/api/admin/blocklist/check-access/${encodeURIComponent(domain)}`, {
            method: "POST",
            headers: {"Content-Type": "application/json"}
        });

        if (!res.ok) throw new Error("Failed to check domain");

        const data = await res.json();
        const resultEl = document.getElementById("checkResult");

        const status = data.status;
        const found = data.foundIn;

        const color = status === "BLOCKED" ? "#c53030" : "#27ae60";
        const badge = status === "BLOCKED" ? "🔴 BLOCKED" : "🟢 ALLOWED";

        let foundBadge = "";
        if (found) {
            const map = {
                "CustomDomains": "🟦 Custom Domain",
                "GlobalBlock": "⬛ Global Blocklist"
            };
            foundBadge = `
                <div class="found-badge">
                    Found in: <strong>${map[found.FoundIn] || found.FoundIn}</strong><br>
                    Source: ${found.Source || 'Unknown'}
                </div>
                <div class="found-hint">
                    If a domain is found in a source list and you want to explicitly allow this domain, 
                    you need to add the domain to the whitelist.
                </div>
            `;
        }

        resultEl.innerHTML = `
            <div class="check-result">
                <div class="domain-name">
                    Domain: <strong>${domain}</strong>
                </div>
                <div class="domain-status" style="color:${color};">
                    ${badge}
                </div>
                ${foundBadge}
            </div>
        `;

    } catch (err) {
        console.error(err);
        AlertManager.show('Fehler bei der Domain-Überprüfung', 'error');
    }
}
//#endregion

//#region Settings Management
let currentConfig = {};

async function loadSettings() {
    try {
        const res = await fetch("/api/admin/settings");
        if (!res.ok) throw new Error('Failed to load settings');
        
        currentConfig = await res.json();
        populateSettingsForm(currentConfig);
    } catch(e) {
        console.error("Failed to load settings:", e);
        AlertManager.show('Fehler beim Laden der Einstellungen', 'error');
    }
}

function populateSettingsForm(cfg) {
    renderUpstreamServers(cfg.dns?.upstream_servers || ['1.1.1.1:53']);
    document.getElementById('dns-listen').value = cfg.dns?.listen_addr || '0.0.0.0:53';
    document.getElementById('dns-tls-listen').value = cfg.dns?.tls_listen_addr || '0.0.0.0:853';
    document.getElementById('tls-cert-pem').value = cfg.dns?.tls_cert_pem_file || 'cert.pem';
    document.getElementById('tls-cert-key').value = cfg.dns?.tls_cert_key_file || 'key.pem';
    document.getElementById('dns-ttl').value = cfg.dns?.cache_ttl_seconds || 600;

    document.getElementById('web-listen').value = cfg.web?.listen_addr || '0.0.0.0:8080';
    document.getElementById('web-cert-pem').value = cfg.web?.cert_pem_file || 'web-cert.pem';
    document.getElementById('web-cert-key').value = cfg.web?.cert_key_file || 'web-key.pem';

    renderBlocklistUrls(cfg.default_blocklist_sources || []);
    document.getElementById('blocklist-interval').value = cfg.blocklist_worker_interval || 60;
}

function renderUpstreamServers(servers) {
    const container = document.getElementById('upstream-list');
    if (!container) return;
    
    container.innerHTML = '';
    
    servers.forEach((server, index) => {
        const div = document.createElement('div');
        div.className = 'upstream-item';
        div.innerHTML = `
            <input type="text" class="setting-input upstream-server" value="${server}" 
                   placeholder="1.1.1.1:53" data-index="${index}">
            <button type="button" class="btn-remove" onclick="removeUpstreamServer(${index})">
                <i class="fas fa-trash"></i>
            </button>
        `;
        container.appendChild(div);
    });
}

function addUpstreamServer(defaultValue = '') {
    const container = document.getElementById('upstream-list');
    const index = container.children.length;
    
    const div = document.createElement('div');
    div.className = 'upstream-item';
    div.innerHTML = `
        <input type="text" class="setting-input upstream-server" value="${defaultValue}" 
               placeholder="1.1.1.1:53" data-index="${index}">
        <button type="button" class="btn-remove" onclick="removeUpstreamServer(${index})">
            <i class="fas fa-trash"></i>
        </button>
    `;
    container.appendChild(div);
}

function removeUpstreamServer(index) {
    const items = document.querySelectorAll('.upstream-item');
    if (items.length > 1) {
        items[index].remove();
        document.querySelectorAll('.upstream-server').forEach((input, i) => {
            input.dataset.index = i;
        });
    } else {
        AlertManager.show('Mindestens ein Upstream-Server ist erforderlich', 'error');
    }
}

function renderBlocklistUrls(urls) {
    const container = document.getElementById('blocklist-urls');
    if (!container) return;
    
    container.innerHTML = '';
    
    urls.forEach((url, index) => {
        const div = document.createElement('div');
        div.className = 'blocklist-item';
        div.innerHTML = `
            <input type="text" class="setting-input blocklist-url" value="${url}" 
                   placeholder="https://..." data-index="${index}">
            <button type="button" class="btn-remove" onclick="removeBlocklistUrl(${index})">
                <i class="fas fa-trash"></i>
            </button>
        `;
        container.appendChild(div);
    });
}

function addBlocklistUrl(defaultValue = '') {
    const container = document.getElementById('blocklist-urls');
    const index = container.children.length;
    
    const div = document.createElement('div');
    div.className = 'blocklist-item';
    div.innerHTML = `
        <input type="text" class="setting-input blocklist-url" value="${defaultValue}" 
               placeholder="https://..." data-index="${index}">
        <button type="button" class="btn-remove" onclick="removeBlocklistUrl(${index})">
            <i class="fas fa-trash"></i>
        </button>
    `;
    container.appendChild(div);
}

function removeBlocklistUrl(index) {
    const items = document.querySelectorAll('.blocklist-item');
    if (items[index]) {
        items[index].remove();
        document.querySelectorAll('.blocklist-url').forEach((input, i) => {
            input.dataset.index = i;
        });
    }
}

async function saveSettings() {
    try {
        const upstreamServers = Array.from(document.querySelectorAll('.upstream-server'))
            .map(input => input.value.trim())
            .filter(val => val !== '');

        if (upstreamServers.length === 0) {
            AlertManager.show('Mindestens ein Upstream-Server ist erforderlich', 'error');
            return;
        }

        const blocklistUrls = Array.from(document.querySelectorAll('.blocklist-url'))
            .map(input => input.value.trim())
            .filter(val => val !== '');

        const config = {
            dns: {
                upstream_servers: upstreamServers,
                listen_addr: document.getElementById('dns-listen').value.trim(),
                tls_listen_addr: document.getElementById('dns-tls-listen').value.trim(),
                tls_cert_pem_file: document.getElementById('tls-cert-pem').value.trim(),
                tls_cert_key_file: document.getElementById('tls-cert-key').value.trim(),
                cache_ttl_seconds: parseInt(document.getElementById('dns-ttl').value) || 600
            },
            web: {
                listen_addr: document.getElementById('web-listen').value.trim(),
                cert_pem_file: document.getElementById('web-cert-pem').value.trim(),
                cert_key_file: document.getElementById('web-cert-key').value.trim()
            },
            default_blocklist_sources: blocklistUrls,
            blocklist_worker_interval: parseInt(document.getElementById('blocklist-interval').value) || 60
        };

        const res = await fetch('/api/admin/settings', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(config)
        });

        if (!res.ok) {
            const error = await res.text();
            throw new Error(error);
        }

        AlertManager.show('Einstellungen erfolgreich gespeichert! DNS-Server muss neu gestartet werden.', 'success');
        currentConfig = config;
    } catch(e) {
        console.error('Failed to save settings:', e);
        AlertManager.show('Fehler beim Speichern der Einstellungen: ' + e.message, 'error');
    }
}
//#endregion

//#region Search Functions
function filterDomains() {
    const search = document.getElementById("domainSearch")?.value.toLowerCase() || '';
    const rows = document.querySelectorAll("#domainsTable tr");
    rows.forEach(row => {
        const domain = row.children[0]?.innerText.toLowerCase() || '';
        row.style.display = domain.includes(search) ? "" : "none";
    });
}

function filterCustomDomains() {
    const search = document.getElementById("customDomainSearch")?.value.toLowerCase() || '';
    const rows = document.querySelectorAll("#customDomainsTable tr");
    rows.forEach(row => {
        const domain = row.children[0]?.innerText.toLowerCase() || '';
        row.style.display = domain.includes(search) ? "" : "none";
    });
}

function filterSources() {
    const search = document.getElementById("sourceSearch")?.value.toLowerCase() || '';
    const rows = document.querySelectorAll("#sourcesTable tr");
    rows.forEach(row => {
        const url = row.children[0]?.innerText.toLowerCase() || '';
        row.style.display = url.includes(search) ? "" : "none";
    });
}

function filterReports() {
    const search = document.getElementById("reportSearch")?.value.toLowerCase() || '';
    const rows = document.querySelectorAll("#reportsTable tr");
    rows.forEach(row => {
        const rowText = row.innerText.toLowerCase();
        row.style.display = rowText.includes(search) ? "" : "none";
    });
}

function filterWhitelistDomains() {
    const search = document.getElementById("whitelistDomainSearch")?.value.toLowerCase() || '';
    const rows = document.querySelectorAll("#whitelistDomainsTable tr");
    rows.forEach(row => {
        const domain = row.children[0]?.innerText.toLowerCase() || '';
        row.style.display = domain.includes(search) ? "" : "none";
    });
}
//#endregion

setInterval(() => {
    loadSystemInfo();
    loadLiveReports();
}, 2000);