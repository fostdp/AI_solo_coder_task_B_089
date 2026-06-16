// ============================================
// 碳纤维加固仿真组件
// ============================================

export const cfrpState = {
    loading: false,
    results: null,
    config: {
        layerCount: 2,
        width: 200,
        reinforceMode: 'bottom'
    }
};

export const panelHTML = `
        <!-- 碳纤维加固面板 -->
        <div class="ext-panel" id="panel-cfrp">
            <div class="ext-panel-header">
                <h3>🔧 碳纤维加固效果仿真</h3>
                <button class="ext-close-btn" data-close="cfrp">×</button>
            </div>
            <div class="ext-panel-content">
                <div class="cfrp-config">
                    <div class="config-row">
                        <label>碳纤维层数：</label>
                        <input type="range" id="cfrp-layers" min="1" max="5" value="2">
                        <span id="cfrp-layers-value">2层</span>
                    </div>
                    <div class="config-row">
                        <label>加固宽度(mm)：</label>
                        <input type="range" id="cfrp-width" min="100" max="400" step="50" value="200">
                        <span id="cfrp-width-value">200mm</span>
                    </div>
                    <div class="config-row">
                        <label>加固方式：</label>
                        <select id="cfrp-mode">
                            <option value="bottom">底贴式 (抗弯加固)</option>
                            <option value="side">侧贴式 (抗剪加固)</option>
                            <option value="u_shaped">U型包裹 (综合加固)</option>
                        </select>
                    </div>
                </div>
                <button class="ext-primary-btn" id="btn-run-cfrp">模拟加固效果</button>
                <div class="cfrp-results" id="cfrp-results">
                    <p class="ext-hint">碳纤维复合材料(CFRP)加固是文物保护领域的先进技术，可有效提高木梁承载力并延长寿命</p>
                </div>
            </div>
        </div>
`;

export function getModeName(mode) {
    const names = {
        'bottom': '底贴式（粘贴于梁底受拉区）',
        'side': '侧贴式（粘贴于梁两侧抗剪）',
        'u_shaped': 'U型包裹（抗弯+抗剪综合加固）'
    };
    return names[mode] || mode;
}

export function bindCFRPEvents(state) {
    const layersSlider = document.getElementById('cfrp-layers');
    const widthSlider = document.getElementById('cfrp-width');
    const layersValue = document.getElementById('cfrp-layers-value');
    const widthValue = document.getElementById('cfrp-width-value');

    layersSlider.addEventListener('input', () => {
        layersValue.textContent = layersSlider.value + '层';
        cfrpState.config.layerCount = parseInt(layersSlider.value);
    });

    widthSlider.addEventListener('input', () => {
        widthValue.textContent = widthSlider.value + 'mm';
        cfrpState.config.width = parseInt(widthSlider.value);
    });

    document.getElementById('cfrp-mode').addEventListener('change', (e) => {
        cfrpState.config.reinforceMode = e.target.value;
    });

    document.getElementById('btn-run-cfrp').addEventListener('click', async () => {
        if (!state.currentSiteId) {
            showToast('请先选择一个栈道遗址', 'warning');
            return;
        }

        cfrpState.loading = true;
        const resultsDiv = document.getElementById('cfrp-results');
        resultsDiv.innerHTML = '<div class="ext-loading">⏳ 正在模拟碳纤维加固效果...</div>';

        try {
            const res = await fetch(`/api/sites/${state.currentSiteId}/simulate-cfrp`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(cfrpState.config)
            });
            const data = await res.json();
            cfrpState.results = data;
            render(data);
        } catch (e) {
            resultsDiv.innerHTML = `<div class="ext-error">❌ 计算失败：${e.message}</div>`;
        } finally {
            cfrpState.loading = false;
        }
    });
}

export function render(data) {
    const resultsDiv = document.getElementById('cfrp-results');
    const eff = data.effectiveness;
    const orig = data.original_sim;
    const reinf = data.reinforced_sim;
    const cfg = data.cfrp_config;

    let html = `<div class="cfrp-summary">
        <h4>🎯 加固效果评估</h4>
        ${eff.recommended ? '<div class="recommend-badge">✅ 推荐采用此加固方案</div>' : '<div class="recommend-badge not-recommended">⚠️ 需进一步评估</div>'}
    </div>`;

    html += '<div class="cfrp-compare-grid">';
    html += '<div class="cfrp-compare-item">';
    html += '<div class="cfrp-label">最大应力</div>';
    html += `<div class="cfrp-values">
        <span class="cfrp-before">${orig.max_wood_stress.toFixed(1)} MPa</span>
        <span class="cfrp-arrow">→</span>
        <span class="cfrp-after">${reinf.max_wood_stress.toFixed(1)} MPa</span>
        <span class="cfrp-improvement good">-${eff.stress_reduction_percent.toFixed(1)}%</span>
    </div>`;
    html += '</div>';

    html += '<div class="cfrp-compare-item">';
    html += '<div class="cfrp-label">最大挠度</div>';
    html += `<div class="cfrp-values">
        <span class="cfrp-before">${orig.max_deflection_mm.toFixed(2)} mm</span>
        <span class="cfrp-arrow">→</span>
        <span class="cfrp-after">${reinf.max_deflection_mm.toFixed(2)} mm</span>
        <span class="cfrp-improvement good">-${eff.deflection_reduction_percent.toFixed(1)}%</span>
    </div>`;
    html += '</div>';

    html += '<div class="cfrp-compare-item">';
    html += '<div class="cfrp-label">安全系数</div>';
    html += `<div class="cfrp-values">
        <span class="cfrp-before">${orig.safety_factor.toFixed(2)}</span>
        <span class="cfrp-arrow">→</span>
        <span class="cfrp-after">${reinf.safety_factor.toFixed(2)}</span>
        <span class="cfrp-improvement good">+${eff.sf_improvement.toFixed(2)}</span>
    </div>`;
    html += '</div>';

    html += '<div class="cfrp-compare-item">';
    html += '<div class="cfrp-label">预计寿命延长</div>';
    html += `<div class="cfrp-values">
        <span class="cfrp-after good">+${eff.lifespan_extension_years.toFixed(0)} 年</span>
    </div>`;
    html += '</div>';
    html += '</div>';

    html += `<div class="cfrp-cost">
        <h5>💰 成本估算</h5>
        <div class="cost-row">
            <span>材料费：</span>
            <span class="cost-value">¥${eff.material_cost.toLocaleString()}</span>
        </div>
        <div class="cost-row">
            <span>施工费：</span>
            <span class="cost-value">¥${eff.construction_cost.toLocaleString()}</span>
        </div>
        <div class="cost-row total">
            <span>总造价：</span>
            <span class="cost-value">¥${(eff.material_cost + eff.construction_cost).toLocaleString()}</span>
        </div>
        <div class="cost-row">
            <span>成本效益比：</span>
            <span class="cost-value">${eff.cost_benefit_ratio.toFixed(1)} 年/万元</span>
        </div>
    </div>`;

    html += `<div class="cfrp-detail">
        <h5>📋 方案详情</h5>
        <p>• 碳纤维层数：${cfg.layer_count}层</p>
        <p>• 碳纤维布宽度：${cfg.width}mm</p>
        <p>• 加固方式：${getModeName(cfg.reinforce_mode)}</p>
        <p>• 材料：高强度碳纤维布(CFRP)，强度${cfg.tensile_strength}MPa</p>
    </div>`;

    resultsDiv.innerHTML = html;
}

export function init(state) {
    bindCFRPEvents(state);
}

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
