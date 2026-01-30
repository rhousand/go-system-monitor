// Global state
let currentUser = null;
let csrfToken = null;  // CSRF token for state-changing requests
let statsInterval = null;
let chartsInitialized = false;
let currentTab = 'dashboard';

// DOM Elements
const loginContainer = document.getElementById('login-container');
const dashboardContainer = document.getElementById('dashboard-container');
const loginForm = document.getElementById('login-form');
const loginError = document.getElementById('login-error');
const logoutBtn = document.getElementById('logout-btn');
const currentUserSpan = document.getElementById('current-user');
const adminSection = document.getElementById('admin-section');
const changePasswordBtn = document.getElementById('change-password-btn');
const changePasswordModal = document.getElementById('change-password-modal');
const changePasswordForm = document.getElementById('change-password-form');
const changePasswordMessage = document.getElementById('change-password-message');

// Login handler
loginForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    loginError.textContent = '';

    const username = document.getElementById('username').value;
    const password = document.getElementById('password').value;

    try {
        const response = await fetch('/api/login', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ username, password }),
        });

        const data = await response.json();

        if (data.success) {
            currentUser = data.user;
            csrfToken = data.csrf_token;  // Store CSRF token for future requests

            showDashboard();
        } else {
            loginError.textContent = data.error || 'Login failed';
        }
    } catch (error) {
        loginError.textContent = 'Network error. Please try again.';
        console.error('Login error:', error);
    }
});

// Logout handler
logoutBtn.addEventListener('click', async () => {
    try {
        // Call logout endpoint to destroy session
        await fetch('/api/logout', {
            method: 'POST',
            headers: {
                'X-CSRF-Token': csrfToken,
            },
        });
    } catch (error) {
        console.error('Logout error:', error);
    } finally {
        // Clear client state regardless of API result
        currentUser = null;
        csrfToken = null;

        if (statsInterval) {
            clearInterval(statsInterval);
            statsInterval = null;
        }

        loginContainer.style.display = 'flex';
        dashboardContainer.style.display = 'none';
        loginForm.reset();
    }
});

// Tab switching functionality
function switchTab(tabName) {
    // Update tab buttons
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.classList.remove('active');
    });
    document.querySelector(`[data-tab="${tabName}"]`).classList.add('active');

    // Update tab content
    document.querySelectorAll('.tab-content').forEach(content => {
        content.classList.remove('active');
    });
    document.getElementById(`${tabName}-tab`).classList.add('active');

    currentTab = tabName;

    // Lazy load charts when Analytics tab is opened
    if (tabName === 'analytics' && !chartsInitialized) {
        startChartUpdates();
        chartsInitialized = true;
    }
}

// Add click event listeners to tab buttons
document.addEventListener('DOMContentLoaded', () => {
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const tabName = btn.getAttribute('data-tab');
            switchTab(tabName);
        });
    });
});

// Password validation with live feedback
function validatePasswordRequirements(password) {
    const requirements = {
        length: password.length >= 8,
        uppercase: /[A-Z]/.test(password),
        lowercase: /[a-z]/.test(password),
        number: /[0-9]/.test(password),
        special: /[!@#$%^&*()_+\-=\[\]{}|;:,.<>?]/.test(password)
    };

    // Update UI indicators
    document.getElementById('req-length').className = requirements.length ? 'valid' : 'invalid';
    document.getElementById('req-uppercase').className = requirements.uppercase ? 'valid' : 'invalid';
    document.getElementById('req-lowercase').className = requirements.lowercase ? 'valid' : 'invalid';
    document.getElementById('req-number').className = requirements.number ? 'valid' : 'invalid';
    document.getElementById('req-special').className = requirements.special ? 'valid' : 'invalid';

    return Object.values(requirements).every(val => val);
}

// Change password modal controls
changePasswordBtn.addEventListener('click', () => {
    changePasswordModal.style.display = 'block';
    changePasswordForm.reset();
    changePasswordMessage.style.display = 'none';
    // Reset all requirement indicators
    document.querySelectorAll('.password-requirements li').forEach(li => {
        li.className = '';
    });
});

// Close modal when clicking X
document.querySelectorAll('.close-modal').forEach(btn => {
    btn.addEventListener('click', () => {
        changePasswordModal.style.display = 'none';
    });
});

// Close modal when clicking outside
window.addEventListener('click', (e) => {
    if (e.target === changePasswordModal) {
        changePasswordModal.style.display = 'none';
    }
});

// Live password validation
document.getElementById('new-password').addEventListener('input', (e) => {
    validatePasswordRequirements(e.target.value);
});

// Change password form submission
changePasswordForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    changePasswordMessage.style.display = 'none';

    const currentPassword = document.getElementById('current-password').value;
    const newPassword = document.getElementById('new-password').value;
    const confirmPassword = document.getElementById('confirm-password').value;

    // Frontend validation
    if (newPassword !== confirmPassword) {
        changePasswordMessage.className = 'message error';
        changePasswordMessage.textContent = 'New passwords do not match';
        changePasswordMessage.style.display = 'block';
        return;
    }

    if (!validatePasswordRequirements(newPassword)) {
        changePasswordMessage.className = 'message error';
        changePasswordMessage.textContent = 'Password does not meet requirements';
        changePasswordMessage.style.display = 'block';
        return;
    }

    if (currentPassword === newPassword) {
        changePasswordMessage.className = 'message error';
        changePasswordMessage.textContent = 'New password must be different from current password';
        changePasswordMessage.style.display = 'block';
        return;
    }

    try {
        const response = await fetch('/api/password/change', {
            method: 'POST',
            headers: {
                'X-CSRF-Token': csrfToken,
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                current_password: currentPassword,
                new_password: newPassword,
                confirm_password: confirmPassword,
            }),
        });

        const data = await response.json();

        if (data.success) {
            changePasswordMessage.className = 'message success';
            changePasswordMessage.textContent = data.message || 'Password changed successfully!';
            changePasswordMessage.style.display = 'block';

            // Auto-close modal after 2 seconds
            setTimeout(() => {
                changePasswordModal.style.display = 'none';
                changePasswordForm.reset();
            }, 2000);
        } else {
            changePasswordMessage.className = 'message error';
            changePasswordMessage.textContent = data.error || 'Failed to change password';
            changePasswordMessage.style.display = 'block';
        }
    } catch (error) {
        changePasswordMessage.className = 'message error';
        changePasswordMessage.textContent = 'Network error. Please try again.';
        changePasswordMessage.style.display = 'block';
        console.error('Change password error:', error);
    }
});

// Show dashboard
function showDashboard() {
    loginContainer.style.display = 'none';
    dashboardContainer.style.display = 'block';
    currentUserSpan.textContent = `Welcome, ${currentUser.username}`;

    // Show admin tab button if user is admin
    if (currentUser.is_admin) {
        document.getElementById('admin-tab-btn').style.display = 'flex';
        loadUsers();
    } else {
        document.getElementById('admin-tab-btn').style.display = 'none';
    }

    // Switch to dashboard tab by default
    switchTab('dashboard');

    // Start fetching system stats
    fetchSystemStats();
    statsInterval = setInterval(fetchSystemStats, 5000); // Update every 5 seconds

    // Start fetching top processes
    fetchTopProcesses();
    setInterval(fetchTopProcesses, 5000); // Update every 5 seconds

    // Charts will be lazy-loaded when Analytics tab is clicked
}

// Fetch system stats
async function fetchSystemStats() {
    try {
        const response = await fetch('/api/system');

        if (response.status === 401) {
            logoutBtn.click();
            return;
        }

        const data = await response.json();

        if (data.success) {
            updateStats(data.data);
        }
    } catch (error) {
        console.error('Error fetching system stats:', error);
    }
}

// Update stats display
function updateStats(stats) {
    // CPU
    document.getElementById('cpu-usage').textContent = stats.cpu.load_average.toFixed(1) + '%';
    document.getElementById('cpu-cores').textContent = stats.cpu.core_count;

    // Show per-core usage
    const coresDetail = document.getElementById('cpu-cores-detail');
    coresDetail.innerHTML = stats.cpu.usage_percent.map((usage, i) =>
        `<div class="core-usage"><span>Core ${i}:</span><span>${usage.toFixed(1)}%</span></div>`
    ).join('');

    // Memory
    const memoryUsedGB = (stats.memory.used / (1024 ** 3)).toFixed(2);
    const memoryTotalGB = (stats.memory.total / (1024 ** 3)).toFixed(2);
    document.getElementById('memory-usage').textContent = stats.memory.used_percent.toFixed(1) + '%';
    document.getElementById('memory-used').textContent = memoryUsedGB + ' GB';
    document.getElementById('memory-total').textContent = memoryTotalGB + ' GB';

    // Storage
    const storageUsedGB = (stats.storage.used / (1024 ** 3)).toFixed(2);
    const storageTotalGB = (stats.storage.total / (1024 ** 3)).toFixed(2);
    document.getElementById('storage-usage').textContent = stats.storage.used_percent.toFixed(1) + '%';
    document.getElementById('storage-used').textContent = storageUsedGB + ' GB';
    document.getElementById('storage-total').textContent = storageTotalGB + ' GB';
    document.getElementById('storage-path').textContent = stats.storage.path;

    // Network (rate-based)
    const networkSentKB = (stats.network.bytes_sent_per_sec / 1024).toFixed(2);
    const networkRecvKB = (stats.network.bytes_recv_per_sec / 1024).toFixed(2);
    document.getElementById('network-sent').textContent = networkSentKB + ' KB/s';
    document.getElementById('network-recv').textContent = networkRecvKB + ' KB/s';
    document.getElementById('network-packets-sent').textContent = stats.network.packets_sent_per_sec.toFixed(1);
    document.getElementById('network-packets-recv').textContent = stats.network.packets_recv_per_sec.toFixed(1);

    // Disk I/O (rate-based)
    const diskReadKB = (stats.disk_io.read_bytes_per_sec / 1024).toFixed(2);
    const diskWriteKB = (stats.disk_io.write_bytes_per_sec / 1024).toFixed(2);
    document.getElementById('disk-read').textContent = diskReadKB + ' KB/s';
    document.getElementById('disk-write').textContent = diskWriteKB + ' KB/s';
    document.getElementById('disk-read-count').textContent = stats.disk_io.read_count_per_sec.toFixed(1);
    document.getElementById('disk-write-count').textContent = stats.disk_io.write_count_per_sec.toFixed(1);
}

// Fetch top processes
async function fetchTopProcesses() {
    try {
        // Fetch top CPU processes
        const cpuResponse = await fetch('/api/system/top-cpu');

        if (cpuResponse.status === 401) {
            return;
        }

        const cpuData = await cpuResponse.json();
        if (cpuData.success) {
            displayTopCPUProcesses(cpuData.data);
        }

        // Fetch top memory processes
        const memResponse = await fetch('/api/system/top-memory');

        if (memResponse.status === 401) {
            return;
        }

        const memData = await memResponse.json();
        if (memData.success) {
            displayTopMemoryProcesses(memData.data);
        }
    } catch (error) {
        console.error('Error fetching top processes:', error);
    }
}

// Display top CPU processes
function displayTopCPUProcesses(processes) {
    const container = document.getElementById('top-cpu-processes');
    if (!processes || processes.length === 0) {
        container.innerHTML = '<p style="color: #999; text-align: center; padding: 20px;">No processes found</p>';
        return;
    }

    container.innerHTML = processes.map(proc => `
        <div class="process-item">
            <div class="process-pid">${proc.pid}</div>
            <div class="process-name" title="${proc.name}">${proc.name}</div>
            <div class="process-value">${proc.cpu_percent.toFixed(1)}%</div>
            <div class="process-username">${proc.username}</div>
        </div>
    `).join('');
}

// Display top memory processes
function displayTopMemoryProcesses(processes) {
    const container = document.getElementById('top-memory-processes');
    if (!processes || processes.length === 0) {
        container.innerHTML = '<p style="color: #999; text-align: center; padding: 20px;">No processes found</p>';
        return;
    }

    container.innerHTML = processes.map(proc => `
        <div class="process-item">
            <div class="process-pid">${proc.pid}</div>
            <div class="process-name" title="${proc.name}">${proc.name}</div>
            <div class="process-value">${proc.memory_mb.toFixed(0)} MB</div>
            <div class="process-username">${proc.username}</div>
        </div>
    `).join('');
}

// Load users (admin only)
async function loadUsers() {
    try {
        const response = await fetch('/api/users');

        const data = await response.json();

        if (data.success) {
            displayUsers(data.data);
        }
    } catch (error) {
        console.error('Error loading users:', error);
    }
}

// Display users in table
function displayUsers(users) {
    const usersList = document.getElementById('users-list');
    usersList.innerHTML = users.map(user => {
        // Calculate if user is locked
        const isLocked = user.failed_login_count >= 5 &&
                        user.lockout_until &&
                        new Date(user.lockout_until) > new Date();

        const lockStatus = isLocked
            ? `<span style="color: #ff6b6b;">🔒 Locked</span>`
            : `<span style="color: #51cf66;">✓ Active</span>`;

        const unlockButton = isLocked && user.id !== currentUser.id
            ? `<button class="btn btn-warning" onclick="unlockUser(${user.id}, '${user.username}')">🔓 Unlock</button>`
            : '';

        return `
        <tr>
            <td>${user.id}</td>
            <td>${user.username}</td>
            <td>${user.is_admin ? 'Yes' : 'No'}</td>
            <td>${lockStatus}</td>
            <td>${new Date(user.created_at).toLocaleString()}</td>
            <td>
                ${user.id !== currentUser.id ?
                    `<button class="btn btn-danger" onclick="deleteUser(${user.id})">Delete</button>
                     <button class="btn btn-secondary" onclick="resetUserPassword(${user.id}, '${user.username}')">Reset Password</button>
                     ${unlockButton}` :
                    '<span style="color: #999;">Current User</span>'}
            </td>
        </tr>
    `;
    }).join('');
}

// Create user handler
const createUserForm = document.getElementById('create-user-form');
const createUserMessage = document.getElementById('create-user-message');

createUserForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    createUserMessage.className = 'message';
    createUserMessage.style.display = 'none';

    const username = document.getElementById('new-username').value;
    const password = document.getElementById('new-password').value;
    const isAdmin = document.getElementById('new-is-admin').checked;

    try {
        const response = await fetch('/api/users', {
            method: 'POST',
            headers: {
                'X-CSRF-Token': csrfToken,
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                username,
                password,
                is_admin: isAdmin,
            }),
        });

        const data = await response.json();

        if (data.success) {
            createUserMessage.className = 'message success';
            createUserMessage.textContent = data.message || 'User created successfully!';
            createUserMessage.style.display = 'block';
            createUserForm.reset();
            loadUsers();
        } else {
            createUserMessage.className = 'message error';
            createUserMessage.textContent = data.error || 'Failed to create user';
            createUserMessage.style.display = 'block';
        }
    } catch (error) {
        createUserMessage.className = 'message error';
        createUserMessage.textContent = 'Network error. Please try again.';
        createUserMessage.style.display = 'block';
        console.error('Create user error:', error);
    }
});

// Delete user
async function deleteUser(userId) {
    if (!confirm('Are you sure you want to delete this user?')) {
        return;
    }

    try {
        const response = await fetch(`/api/users/${userId}`, {
            method: 'DELETE',
            headers: {
                'X-CSRF-Token': csrfToken,
            },
        });

        const data = await response.json();

        if (data.success) {
            loadUsers();
        } else {
            alert('Failed to delete user: ' + (data.error || data.message));
        }
    } catch (error) {
        alert('Network error. Please try again.');
        console.error('Delete user error:', error);
    }
}

// Admin reset user password
async function resetUserPassword(userId, username) {
    const newPassword = prompt(`Enter new password for user "${username}":\n\nPassword requirements:\n- At least 8 characters\n- One uppercase letter\n- One lowercase letter\n- One number\n- One special character`);

    if (!newPassword) {
        return; // User cancelled
    }

    // Basic client-side validation
    const passwordRegex = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[!@#$%^&*()_+\-=\[\]{}|;:,.<>?]).{8,}$/;
    if (!passwordRegex.test(newPassword)) {
        alert('Password does not meet requirements');
        return;
    }

    try {
        const response = await fetch('/api/password/admin-reset', {
            method: 'POST',
            headers: {
                'X-CSRF-Token': csrfToken,
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({
                user_id: userId,
                new_password: newPassword,
            }),
        });

        const data = await response.json();

        if (data.success) {
            alert(data.message || 'Password reset successfully!');
        } else {
            alert('Failed to reset password: ' + (data.error || data.message));
        }
    } catch (error) {
        alert('Network error. Please try again.');
        console.error('Reset password error:', error);
    }
}

// Admin unlock user account
async function unlockUser(userId, username) {
    if (!confirm(`Unlock account for user "${username}"?`)) {
        return;
    }

    try {
        const response = await fetch(`/api/users/${userId}/unlock`, {
            method: 'POST',
            headers: {
                'X-CSRF-Token': csrfToken,
            },
        });

        const data = await response.json();

        if (data.success) {
            alert(data.message || 'Account unlocked successfully!');
            loadUsers(); // Refresh user list
        } else {
            alert('Failed to unlock account: ' + (data.error || data.message));
        }
    } catch (error) {
        alert('Network error. Please try again.');
        console.error('Unlock user error:', error);
    }
}

// Check for existing session on page load
window.addEventListener('DOMContentLoaded', async () => {
    try {
        // Check if we have an active session
        const response = await fetch('/api/auth/user');

        if (response.ok) {
            const data = await response.json();
            if (data.success) {
                currentUser = data.user;
                csrfToken = data.csrf_token;
                showDashboard();
            }
        }
        // If no session or error, stay on login page (default state)
    } catch (error) {
        console.error('Session check error:', error);
        // Stay on login page if session check fails
    }
});

// Chart instances
let cpuChart = null;
let memoryChart = null;
let storageChart = null;
let networkChart = null;
let diskioChart = null;

// Fetch and render historical charts
async function fetchAndRenderCharts() {
    try {
        const response = await fetch('/api/system/history');

        if (response.status === 401) {
            return;
        }

        const data = await response.json();

        if (data.success && data.data.length > 0) {
            renderCharts(data.data);
        }
    } catch (error) {
        console.error('Error fetching historical data:', error);
    }
}

// Render all charts
function renderCharts(history) {
    const timestamps = history.map(point => new Date(point.timestamp).toLocaleTimeString());

    // CPU Chart - Multiple lines (one per core + average)
    renderCPUChart(history, timestamps);

    // Memory Chart
    renderMemoryChart(history, timestamps);

    // Storage Chart
    renderStorageChart(history, timestamps);

    // Network Chart
    renderNetworkChart(history, timestamps);

    // Disk I/O Chart
    renderDiskIOChart(history, timestamps);
}

// Render CPU chart with per-core lines and average
function renderCPUChart(history, timestamps) {
    const ctx = document.getElementById('cpu-chart').getContext('2d');

    // Get number of cores from first data point
    const coreCount = history[0]?.cpu.core_count || 0;

    // Prepare datasets: one for each core + one for average
    const datasets = [];

    // Color palette for cores
    const colors = [
        '#FF6384', '#36A2EB', '#FFCE56', '#4BC0C0', '#9966FF', '#FF9F40',
        '#FF6384', '#C9CBCF', '#4BC0C0', '#FF6384', '#36A2EB', '#FFCE56',
        '#FF9F40', '#9966FF', '#4BC0C0', '#FF6384'
    ];

    // Add line for each core
    for (let i = 0; i < coreCount; i++) {
        datasets.push({
            label: `Core ${i}`,
            data: history.map(point => point.cpu.usage_percent[i] || 0),
            borderColor: colors[i % colors.length],
            backgroundColor: 'transparent',
            borderWidth: 1,
            pointRadius: 0,
            tension: 0.1
        });
    }

    // Add average line (thicker)
    datasets.push({
        label: 'Average',
        data: history.map(point => point.cpu.load_average),
        borderColor: '#000000',
        backgroundColor: 'transparent',
        borderWidth: 3,
        pointRadius: 0,
        tension: 0.1
    });

    if (cpuChart) {
        cpuChart.destroy();
    }

    cpuChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: timestamps,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    display: true,
                    position: 'top'
                },
                title: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    max: 100,
                    title: {
                        display: true,
                        text: 'Usage (%)'
                    }
                },
                x: {
                    title: {
                        display: true,
                        text: 'Time'
                    },
                    ticks: {
                        maxTicksLimit: 12
                    }
                }
            }
        }
    });
}

// Render Memory chart
function renderMemoryChart(history, timestamps) {
    const ctx = document.getElementById('memory-chart').getContext('2d');

    const datasets = [
        {
            label: 'Used',
            data: history.map(point => (point.memory.used / (1024 ** 3)).toFixed(2)),
            borderColor: '#FF6384',
            backgroundColor: 'rgba(255, 99, 132, 0.1)',
            borderWidth: 2,
            pointRadius: 0,
            fill: true,
            tension: 0.1
        },
        {
            label: 'Total',
            data: history.map(point => (point.memory.total / (1024 ** 3)).toFixed(2)),
            borderColor: '#36A2EB',
            backgroundColor: 'transparent',
            borderWidth: 2,
            pointRadius: 0,
            tension: 0.1,
            borderDash: [5, 5]
        },
        {
            label: 'Usage %',
            data: history.map(point => point.memory.used_percent.toFixed(1)),
            borderColor: '#FFCE56',
            backgroundColor: 'transparent',
            borderWidth: 2,
            pointRadius: 0,
            tension: 0.1,
            yAxisID: 'y1'
        }
    ];

    if (memoryChart) {
        memoryChart.destroy();
    }

    memoryChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: timestamps,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    display: true,
                    position: 'top'
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    title: {
                        display: true,
                        text: 'Memory (GB)'
                    },
                    position: 'left'
                },
                y1: {
                    beginAtZero: true,
                    max: 100,
                    title: {
                        display: true,
                        text: 'Percentage (%)'
                    },
                    position: 'right',
                    grid: {
                        drawOnChartArea: false
                    }
                },
                x: {
                    title: {
                        display: true,
                        text: 'Time'
                    },
                    ticks: {
                        maxTicksLimit: 12
                    }
                }
            }
        }
    });
}

// Render Storage chart
function renderStorageChart(history, timestamps) {
    const ctx = document.getElementById('storage-chart').getContext('2d');

    const datasets = [
        {
            label: 'Used',
            data: history.map(point => (point.storage.used / (1024 ** 3)).toFixed(2)),
            borderColor: '#4BC0C0',
            backgroundColor: 'rgba(75, 192, 192, 0.1)',
            borderWidth: 2,
            pointRadius: 0,
            fill: true,
            tension: 0.1
        },
        {
            label: 'Total',
            data: history.map(point => (point.storage.total / (1024 ** 3)).toFixed(2)),
            borderColor: '#9966FF',
            backgroundColor: 'transparent',
            borderWidth: 2,
            pointRadius: 0,
            tension: 0.1,
            borderDash: [5, 5]
        },
        {
            label: 'Usage %',
            data: history.map(point => point.storage.used_percent.toFixed(1)),
            borderColor: '#FF9F40',
            backgroundColor: 'transparent',
            borderWidth: 2,
            pointRadius: 0,
            tension: 0.1,
            yAxisID: 'y1'
        }
    ];

    if (storageChart) {
        storageChart.destroy();
    }

    storageChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: timestamps,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    display: true,
                    position: 'top'
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    title: {
                        display: true,
                        text: 'Storage (GB)'
                    },
                    position: 'left'
                },
                y1: {
                    beginAtZero: true,
                    max: 100,
                    title: {
                        display: true,
                        text: 'Percentage (%)'
                    },
                    position: 'right',
                    grid: {
                        drawOnChartArea: false
                    }
                },
                x: {
                    title: {
                        display: true,
                        text: 'Time'
                    },
                    ticks: {
                        maxTicksLimit: 12
                    }
                }
            }
        }
    });
}

// Render network chart with sent/received data
function renderNetworkChart(history, timestamps) {
    const ctx = document.getElementById('network-chart').getContext('2d');

    const datasets = [
        {
            label: 'Sent (KB/s)',
            data: history.map(point => (point.network.bytes_sent_per_sec / 1024).toFixed(2)),
            borderColor: '#36A2EB',
            backgroundColor: 'rgba(54, 162, 235, 0.1)',
            borderWidth: 2,
            pointRadius: 0,
            fill: true,
            tension: 0.1
        },
        {
            label: 'Received (KB/s)',
            data: history.map(point => (point.network.bytes_recv_per_sec / 1024).toFixed(2)),
            borderColor: '#FF6384',
            backgroundColor: 'rgba(255, 99, 132, 0.1)',
            borderWidth: 2,
            pointRadius: 0,
            fill: true,
            tension: 0.1
        }
    ];

    if (networkChart) {
        networkChart.destroy();
    }

    networkChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: timestamps,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    display: true,
                    position: 'top'
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    title: {
                        display: true,
                        text: 'Traffic (KB/s)'
                    }
                },
                x: {
                    title: {
                        display: true,
                        text: 'Time'
                    },
                    ticks: {
                        maxTicksLimit: 12
                    }
                }
            }
        }
    });
}

// Render disk I/O chart with read/write data
function renderDiskIOChart(history, timestamps) {
    const ctx = document.getElementById('diskio-chart').getContext('2d');

    const datasets = [
        {
            label: 'Read (KB/s)',
            data: history.map(point => (point.disk_io.read_bytes_per_sec / 1024).toFixed(2)),
            borderColor: '#4BC0C0',
            backgroundColor: 'rgba(75, 192, 192, 0.1)',
            borderWidth: 2,
            pointRadius: 0,
            fill: true,
            tension: 0.1
        },
        {
            label: 'Write (KB/s)',
            data: history.map(point => (point.disk_io.write_bytes_per_sec / 1024).toFixed(2)),
            borderColor: '#FF9F40',
            backgroundColor: 'rgba(255, 159, 64, 0.1)',
            borderWidth: 2,
            pointRadius: 0,
            fill: true,
            tension: 0.1
        }
    ];

    if (diskioChart) {
        diskioChart.destroy();
    }

    diskioChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: timestamps,
            datasets: datasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    display: true,
                    position: 'top'
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    title: {
                        display: true,
                        text: 'I/O (KB/s)'
                    }
                },
                x: {
                    title: {
                        display: true,
                        text: 'Time'
                    },
                    ticks: {
                        maxTicksLimit: 12
                    }
                }
            }
        }
    });
}

// Update charts periodically (every 60 seconds to match collection interval)
function startChartUpdates() {
    // Initial fetch
    fetchAndRenderCharts();

    // Update every 60 seconds
    setInterval(fetchAndRenderCharts, 60000);
}
