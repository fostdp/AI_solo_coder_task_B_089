// ============================================
// 栈道形式对比组件
// 从 extensions.js 中提取，使用 ES6 模块语法
// ============================================

// 状态管理
export const plankCompareState = {
    loading: false,
    results: null,
    selectedType: 'standard'
};

// 栈道形式对比面板HTML
export const plankComparePanelHTML = `
<!-- 栈道形式对比面板 -->
<div class="ext-panel" id="panel-plank-compare">
    <div class="ext-panel-header">
        <h3>🏗️ 栈道形式结构对比</h3>
        <button class="ext-close-btn" data-close="plank-compare">×</button>
    </div>
    <div class="ext-panel-content">
        <div class="plank-type-selector">
            <button class="plank-type-btn active" data-type="standard">标准式</button>
            <button class="plank-type-btn" data-type="no_pillar">无柱式</button>
            <button class="plank-type-btn" data-type="cliff_hugging">依崖式</button>
        </div>
        <button class="ext-primary-btn" id="btn-run-plank-compare">运行对比分析</button>
        <div class="plank-compare-results" id="plank-compare-results">
            <p class="ext-hint">点击"运行对比分析"，系统将对三种栈道形式进行有限元仿真对比</p>
        </div>
    </div>
</div>
`;

// 栈道形式对比事件绑定
export function bindPlankCompareEvents(state) {
    // 类型选择
    document.querySelectorAll('.plank-type-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            document.querySelectorAll('.plank-type-btn').forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            plankCompareState.selectedType = btn.dataset.type;
        });
    });

    // 运行对比
    document.getElementById('btn-run-plank-compare').addEventListener('click', async () => {
        if (!state.currentSiteId) {
            showToast('请先选择一个栈道遗址', 'warning');
            return;
        }

        plankCompareState.loading = true;
        const resultsDiv = document.getElementById('plank-compare-results');
        resultsDiv.innerHTML = '<div class="ext-loading">⏳ 正在进行三种栈道形式的有限元对比分析，预计需要10-30秒...</div>';

        try {
            const res = await fetch(`/api/sites/${state.currentSiteId}/compare-plank-types/sync`, {
                method: 'POST'
            });
            const data = await res.json();
            plankCompareState.results = data;
            render(data);
        } catch (e) {
            resultsDiv.innerHTML = `<div class="ext-error">❌ 计算失败：${e.message}</div>`;
        } finally {
            plankCompareState.loading = false;
        }
    });
}

// 渲染栈道形式对比结果
export function render(data) {
    const resultsDiv = document.getElementById('plank-compare-results');
    const result = data.comparison_result;
    
    const typeNames = {
        'standard': '标准式',
        'no_pillar': '无柱式',
        'cliff_hugging': '依崖式'
    };

    let html = `<div class="compare-summary">
        <h4>✨ 推荐方案：<span class="best-type">${typeNames[result.best_type]}</span></h4>
    </div>`;

    html += '<div class="compare-table-wrap"><table class="compare-table"><thead><tr><th>对比项</th>';
    for (const type of data.compare_types) {
        const bestClass = type === result.best_type ? 'best-value' : '';
        html += `<th class="${bestClass}">${typeNames[type]}</th>`;
    }
    html += '</tr></thead><tbody>';

    // 应力对比
    html += '<tr><td>最大应力(MPa)</td>';
    for (const type of data.compare_types) {
        const sim = data.simulations[type];
        const ratio = result.stress_ratio[type];
        const bestClass = type === result.best_type ? 'best-value' : '';
        html += `<td class="${bestClass}">${sim.max_wood_stress.toFixed(1)} <small class="ratio">(×${ratio.toFixed(2)})</small></td>`;
    }
    html += '</tr>';

    // 挠度对比
    html += '<tr><td>最大挠度(mm)</td>';
    for (const type of data.compare_types) {
        const sim = data.simulations[type];
        const ratio = result.deflection_ratio[type];
        const bestClass = type === result.best_type ? 'best-value' : '';
        html += `<td class="${bestClass}">${sim.max_deflection_mm.toFixed(2)} <small class="ratio">(×${ratio.toFixed(2)})</small></td>`;
    }
    html += '</tr>';

    // 安全系数对比
    html += '<tr><td>安全系数</td>';
    for (const type of data.compare_types) {
        const sf = result.sf_comparison[type];
        const bestClass = type === result.best_type ? 'best-value' : '';
        const sfClass = sf >= 2.0 ? 'sf-good' : sf >= 1.5 ? 'sf-warning' : 'sf-danger';
        html += `<td class="${bestClass} ${sfClass}">${sf.toFixed(2)}</td>`;
    }
    html += '</tr>';

    // 材料用量
    html += '<tr><td>木材用量(m³)</td>';
    for (const type of data.compare_types) {
        const vol = result.material_usage[type];
        html += `<td>${vol.toFixed(1)}</td>`;
    }
    html += '</tr>';

    html += '</tbody></table></div>';

    // 优缺点
    for (const type of data.compare_types) {
        html += `<div class="type-pros-cons">
            <h5>${typeNames[type]}</h5>
            <div class="pros"><strong>✅ 优点：</strong>${result.advantages[type].join('；')}</div>
            <div class="cons"><strong>⚠️ 缺点：</strong>${result.disadvantages[type].join('；')}</div>
        </div>`;
    }

    resultsDiv.innerHTML = html;
}

// 初始化函数
export function init(state) {
    bindPlankCompareEvents(state);
}

// Toast通知（复用现有或简易实现）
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
