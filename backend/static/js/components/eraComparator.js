const eraCompareState = {
    loading: false,
    results: null,
    modernType: 'suspension'
};

const panelHTML = `
        <!-- 跨时代对比面板 -->
        <div class="ext-panel" id="panel-era-compare">
            <div class="ext-panel-header">
                <h3>⏱️ 跨时代桥梁对比</h3>
                <button class="ext-close-btn" data-close="era-compare">×</button>
            </div>
            <div class="ext-panel-content">
                <div class="era-bridge-selector">
                    <label>选择现代桥型：</label>
                    <select id="modern-bridge-type">
                        <option value="suspension">现代悬索桥 (最大跨度1991m)</option>
                        <option value="cable_stayed">斜拉桥 (最大跨度1104m)</option>
                        <option value="box_girder">预应力混凝土箱梁桥 (最大跨度300m)</option>
                    </select>
                </div>
                <button class="ext-primary-btn" id="btn-run-era-compare">开始跨时代对比</button>
                <div class="era-compare-results" id="era-compare-results">
                    <p class="ext-hint">对比公元前300年的古栈道与21世纪的现代桥梁，感受2300年的工程技术跨越</p>
                </div>
            </div>
        </div>
`;

function showToast(message, type = 'info') {
    if (window.showToast) {
        window.showToast(message, type);
        return;
    }
    
    const toast = document.createElement('div');
    toast.className = `toast toast-${type}`;
    toast.textContent = message;
    toast.style.cssText = `
        position: fixed; top: 20px; right: 20px;
        padding: 12px 20px; background: rgba(0,0,0,0.85);
        color: white; border-radius: 8px; z-index: 10000;
        animation: slideIn 0.3s ease;
    `;
    document.body.appendChild(toast);
    
    setTimeout(() => {
        toast.style.animation = 'slideOut 0.3s ease';
        setTimeout(() => toast.remove(), 300);
    }, 3000);
}

function bindEraCompareEvents(state) {
    document.getElementById('btn-run-era-compare').addEventListener('click', async () => {
        if (!state.currentSiteId) {
            showToast('请先选择一个栈道遗址', 'warning');
            return;
        }

        const modernType = document.getElementById('modern-bridge-type').value;
        eraCompareState.loading = true;
        const resultsDiv = document.getElementById('era-compare-results');
        resultsDiv.innerHTML = '<div class="ext-loading">⏳ 正在进行跨时代力学对比分析...</div>';

        try {
            const res = await fetch(`/api/sites/${state.currentSiteId}/compare-era`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ modern_bridge_type: modernType })
            });
            const data = await res.json();
            eraCompareState.results = data;
            renderEraCompareResults(data);
        } catch (e) {
            resultsDiv.innerHTML = `<div class="ext-error">❌ 计算失败：${e.message}</div>`;
        } finally {
            eraCompareState.loading = false;
        }
    });
}

function renderEraCompareResults(data) {
    const resultsDiv = document.getElementById('era-compare-results');
    const ancient = data.ancient_bridge;
    const modern = data.modern_bridge;
    const compare = data.comparison_data;

    const modernNames = {
        'suspension': '现代悬索桥',
        'cable_stayed': '斜拉桥',
        'box_girder': '预应力混凝土箱梁桥'
    };

    let html = `<div class="era-header">
        <div class="era-side ancient">
            <div class="era-year">${ancient.construction_year < 0 ? '公元前' + (-ancient.construction_year) : '公元' + ancient.construction_year}年</div>
            <div class="era-name">古栈道</div>
            <div class="era-material">${ancient.material_wood} + ${ancient.material_rock}</div>
        </div>
        <div class="era-vs">VS</div>
        <div class="era-side modern">
            <div class="era-year">${modern.construction_year}年</div>
            <div class="era-name">${modernNames[modern.type] || '现代桥梁'}</div>
            <div class="era-material">${modern.main_material}</div>
        </div>
    </div>`;

    html += '<div class="era-stats"><div class="stat-item">';
    html += `<div class="stat-label">最大跨度</div>`;
    html += `<div class="stat-values">
        <span class="ancient-val">${ancient.max_span.toFixed(1)}m</span>
        <span class="stat-arrow">→</span>
        <span class="modern-val">${modern.max_span.toFixed(0)}m</span>
        <span class="stat-ratio">×${compare.span_ratio.toFixed(0)}</span>
    </div>`;
    html += '</div>';

    html += '<div class="stat-item">';
    html += `<div class="stat-label">材料强度</div>`;
    html += `<div class="stat-values">
        <span class="ancient-val">~15MPa</span>
        <span class="stat-arrow">→</span>
        <span class="modern-val">${modern.cable_strength.toFixed(0)}MPa</span>
        <span class="stat-ratio">×${compare.strength_ratio.toFixed(0)}</span>
    </div>`;
    html += '</div>';

    html += '<div class="stat-item">';
    html += `<div class="stat-label">材料效率</div>`;
    html += `<div class="stat-values">
        <span class="ancient-val">1.0</span>
        <span class="stat-arrow">→</span>
        <span class="modern-val">${compare.material_efficiency.toFixed(1)}</span>
        <span class="stat-ratio">×${compare.material_efficiency.toFixed(1)}</span>
    </div>`;
    html += '</div>';

    html += '<div class="stat-item">';
    html += `<div class="stat-label">安全储备</div>`;
    html += `<div class="stat-values">
        <span class="ancient-val">${ancient.safety_factor.toFixed(2)}</span>
        <span class="stat-arrow">→</span>
        <span class="modern-val">${modern.safety_factor.toFixed(2)}</span>
        <span class="stat-ratio">×${compare.safety_margin_ratio.toFixed(1)}</span>
    </div>`;
    html += '</div>';

    html += '<div class="stat-item">';
    html += `<div class="stat-label">施工难度</div>`;
    html += `<div class="stat-values">
        <span class="ancient-val difficulty-high">${compare.construction_difficulty_ancient}/10 🔥🔥🔥</span>
        <span class="stat-arrow">→</span>
        <span class="modern-val">${compare.modern_difficulty}/10</span>
    </div>`;
    html += '</div>';

    html += '<div class="stat-item">';
    html += `<div class="stat-label">设计寿命</div>`;
    html += `<div class="stat-values">
        <span class="ancient-val">${compare.durability_years.ancient.toFixed(0)}年</span>
        <span class="stat-arrow">↔</span>
        <span class="modern-val">${compare.durability_years.modern.toFixed(0)}年</span>
    </div>`;
    html += '</div></div>';

    html += `<div class="tech-leap">
        <h4>🌉 技术跨越</h4>
        <p>${compare.technological_leap}</p>
    </div>`;

    resultsDiv.innerHTML = html;
}

export function init(state) {
    bindEraCompareEvents(state);
}

export function render(data) {
    renderEraCompareResults(data);
}

export function getEraCompareState() {
    return eraCompareState;
}

export { panelHTML, bindEraCompareEvents, renderEraCompareResults };
