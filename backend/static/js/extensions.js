// ============================================
// 前端扩展功能：栈道形式对比、跨时代对比、碳纤维加固、虚拟漫游
// 新增独立文件，不修改原有JS代码
// ============================================

import * as THREE from 'three';
import { PointerLockControls } from 'three/addons/controls/PointerLockControls.js';

// 扩展状态
export const extState = {
    activeTab: null, // 'plank-compare', 'era-compare', 'cfrp', 'virtual-walk'
    plankCompare: {
        loading: false,
        results: null,
        selectedType: 'standard'
    },
    eraCompare: {
        loading: false,
        results: null,
        modernType: 'suspension'
    },
    cfrp: {
        loading: false,
        results: null,
        config: {
            layerCount: 2,
            width: 200,
            reinforceMode: 'bottom'
        }
    },
    virtualWalk: {
        active: false,
        path: null,
        effects: null,
        adventureLevel: 0,
        autoPlay: false,
        currentWaypointIndex: 0,
        progress: 0,
        storyIndex: 0,
        showStory: false,
        currentStory: null
    }
};

// 初始化扩展UI
export function initExtensions(state) {
    setupExtensionButtons(state);
    setupExtensionPanels(state);
}

// 设置扩展按钮（添加到左侧栏）
function setupExtensionButtons(state) {
    const sidebar = document.querySelector('.sidebar-content');
    if (!sidebar) return;

    // 插入到"显示控制"之前
    const displaySection = document.querySelector('.sidebar-section:last-of-type');
    
    const extSection = document.createElement('div');
    extSection.className = 'sidebar-section';
    extSection.innerHTML = `
        <h4>🚀 功能扩展</h4>
        <div class="ext-buttons">
            <button class="ext-btn" data-ext="plank-compare">
                <span class="ext-icon">🏗️</span>
                <span>栈道形式对比</span>
            </button>
            <button class="ext-btn" data-ext="era-compare">
                <span class="ext-icon">⏱️</span>
                <span>跨时代对比</span>
            </button>
            <button class="ext-btn" data-ext="cfrp">
                <span class="ext-icon">🔧</span>
                <span>碳纤维加固</span>
            </button>
            <button class="ext-btn" data-ext="virtual-walk">
                <span class="ext-icon">🚶</span>
                <span>虚拟走栈道</span>
            </button>
        </div>
    `;
    
    sidebar.insertBefore(extSection, displaySection);

    // 绑定按钮事件
    extSection.querySelectorAll('.ext-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const extType = btn.dataset.ext;
            toggleExtension(state, extType);
        });
    });
}

// 设置扩展面板容器
function setupExtensionPanels(state) {
    const app = document.getElementById('app');
    if (!app) return;

    const panelsContainer = document.createElement('div');
    panelsContainer.id = 'extension-panels';
    panelsContainer.innerHTML = `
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

        <!-- 虚拟漫游面板 -->
        <div class="ext-panel" id="panel-virtual-walk">
            <div class="ext-panel-header">
                <h3>🚶 虚拟走栈道体验</h3>
                <button class="ext-close-btn" data-close="virtual-walk">×</button>
            </div>
            <div class="ext-panel-content">
                <div class="walk-info">
                    <div class="adventure-meter">
                        <div class="meter-label">惊险程度</div>
                        <div class="meter-bar">
                            <div class="meter-fill" id="adventure-fill" style="width: 30%"></div>
                        </div>
                        <div class="meter-value"><span id="adventure-value">3</span> / 10</div>
                    </div>
                    <div class="walk-tip" id="walk-tip">点击"开始虚拟漫游"，穿越千年栈道，感受古人行路之难</div>
                </div>
                <div class="walk-controls">
                    <button class="ext-primary-btn" id="btn-start-walk">🎬 开始虚拟漫游</button>
                    <button class="ext-secondary-btn" id="btn-auto-walk" style="display:none">▶️ 自动漫游</button>
                    <button class="ext-secondary-btn" id="btn-exit-walk" style="display:none">⏹️ 退出漫游</button>
                </div>
                <div class="walk-instructions" id="walk-instructions" style="display:none">
                    <p><strong>操作说明：</strong></p>
                    <p>🖱️ 鼠标移动：环顾四周</p>
                    <p>⌨️ W/↑：前进 &nbsp;&nbsp; S/↓：后退</p>
                    <p>⌨️ A/←：左移 &nbsp;&nbsp; D/→：右移</p>
                    <p>⎋ ESC：退出漫游模式</p>
                    <p class="walk-warning">⚠️ 高空体验，恐高者慎入！</p>
                </div>
            </div>
        </div>

        <!-- 漫游时的故事弹窗 -->
        <div class="story-popup" id="story-popup" style="display:none">
            <div class="story-content">
                <h4 id="story-title"></h4>
                <p id="story-text"></p>
                <button class="ext-close-btn" id="story-close">继续前行</button>
            </div>
        </div>
    `;
    
    app.appendChild(panelsContainer);

    // 绑定关闭按钮
    panelsContainer.querySelectorAll('.ext-close-btn[data-close]').forEach(btn => {
        btn.addEventListener('click', () => {
            const extType = btn.dataset.close;
            closeExtension(state, extType);
        });
    });

    // 绑定各功能按钮
    bindPlankCompareEvents(state);
    bindEraCompareEvents(state);
    bindCFRPEvents(state);
    bindVirtualWalkEvents(state);
}

// 切换扩展面板
function toggleExtension(state, extType) {
    // 关闭其他面板
    document.querySelectorAll('.ext-panel.active').forEach(p => {
        p.classList.remove('active');
    });
    
    const panel = document.getElementById(`panel-${extType}`);
    if (!panel) return;

    if (extState.activeTab === extType) {
        // 关闭当前面板
        panel.classList.remove('active');
        extState.activeTab = null;
    } else {
        // 打开新面板
        panel.classList.add('active');
        extState.activeTab = extType;
        
        // 如果是虚拟漫游，加载信息
        if (extType === 'virtual-walk' && state.currentSiteId) {
            loadAdventureInfo(state);
        }
    }
}

// 关闭扩展面板
function closeExtension(state, extType) {
    const panel = document.getElementById(`panel-${extType}`);
    if (panel) {
        panel.classList.remove('active');
    }
    if (extState.activeTab === extType) {
        extState.activeTab = null;
    }
    
    // 如果是虚拟漫游，退出漫游模式
    if (extType === 'virtual-walk' && extState.virtualWalk.active) {
        exitVirtualWalk(state);
    }
}

// ============================================
// 栈道形式对比事件绑定
// ============================================
function bindPlankCompareEvents(state) {
    // 类型选择
    document.querySelectorAll('.plank-type-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            document.querySelectorAll('.plank-type-btn').forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
            extState.plankCompare.selectedType = btn.dataset.type;
        });
    });

    // 运行对比
    document.getElementById('btn-run-plank-compare').addEventListener('click', async () => {
        if (!state.currentSiteId) {
            showToast('请先选择一个栈道遗址', 'warning');
            return;
        }

        extState.plankCompare.loading = true;
        const resultsDiv = document.getElementById('plank-compare-results');
        resultsDiv.innerHTML = '<div class="ext-loading">⏳ 正在进行三种栈道形式的有限元对比分析，预计需要10-30秒...</div>';

        try {
            const res = await fetch(`/api/sites/${state.currentSiteId}/compare-plank-types/sync`, {
                method: 'POST'
            });
            const data = await res.json();
            extState.plankCompare.results = data;
            renderPlankCompareResults(data);
        } catch (e) {
            resultsDiv.innerHTML = `<div class="ext-error">❌ 计算失败：${e.message}</div>`;
        } finally {
            extState.plankCompare.loading = false;
        }
    });
}

// 渲染栈道形式对比结果
function renderPlankCompareResults(data) {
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

// ============================================
// 跨时代对比事件绑定
// ============================================
function bindEraCompareEvents(state) {
    document.getElementById('btn-run-era-compare').addEventListener('click', async () => {
        if (!state.currentSiteId) {
            showToast('请先选择一个栈道遗址', 'warning');
            return;
        }

        const modernType = document.getElementById('modern-bridge-type').value;
        extState.eraCompare.loading = true;
        const resultsDiv = document.getElementById('era-compare-results');
        resultsDiv.innerHTML = '<div class="ext-loading">⏳ 正在进行跨时代力学对比分析...</div>';

        try {
            const res = await fetch(`/api/sites/${state.currentSiteId}/compare-era`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ modern_bridge_type: modernType })
            });
            const data = await res.json();
            extState.eraCompare.results = data;
            renderEraCompareResults(data);
        } catch (e) {
            resultsDiv.innerHTML = `<div class="ext-error">❌ 计算失败：${e.message}</div>`;
        } finally {
            extState.eraCompare.loading = false;
        }
    });
}

// 渲染跨时代对比结果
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

    // 技术跨越描述
    html += `<div class="tech-leap">
        <h4>🌉 技术跨越</h4>
        <p>${compare.technological_leap}</p>
    </div>`;

    resultsDiv.innerHTML = html;
}

// ============================================
// 碳纤维加固事件绑定
// ============================================
function bindCFRPEvents(state) {
    const layersSlider = document.getElementById('cfrp-layers');
    const widthSlider = document.getElementById('cfrp-width');
    const layersValue = document.getElementById('cfrp-layers-value');
    const widthValue = document.getElementById('cfrp-width-value');

    layersSlider.addEventListener('input', () => {
        layersValue.textContent = layersSlider.value + '层';
        extState.cfrp.config.layerCount = parseInt(layersSlider.value);
    });

    widthSlider.addEventListener('input', () => {
        widthValue.textContent = widthSlider.value + 'mm';
        extState.cfrp.config.width = parseInt(widthSlider.value);
    });

    document.getElementById('cfrp-mode').addEventListener('change', (e) => {
        extState.cfrp.config.reinforceMode = e.target.value;
    });

    document.getElementById('btn-run-cfrp').addEventListener('click', async () => {
        if (!state.currentSiteId) {
            showToast('请先选择一个栈道遗址', 'warning');
            return;
        }

        extState.cfrp.loading = true;
        const resultsDiv = document.getElementById('cfrp-results');
        resultsDiv.innerHTML = '<div class="ext-loading">⏳ 正在模拟碳纤维加固效果...</div>';

        try {
            const res = await fetch(`/api/sites/${state.currentSiteId}/simulate-cfrp`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(extState.cfrp.config)
            });
            const data = await res.json();
            extState.cfrp.results = data;
            renderCFRPResults(data);
        } catch (e) {
            resultsDiv.innerHTML = `<div class="ext-error">❌ 计算失败：${e.message}</div>`;
        } finally {
            extState.cfrp.loading = false;
        }
    });
}

// 渲染碳纤维加固结果
function renderCFRPResults(data) {
    const resultsDiv = document.getElementById('cfrp-results');
    const eff = data.effectiveness;
    const orig = data.original_sim;
    const reinf = data.reinforced_sim;
    const cfg = data.cfrp_config;

    let html = `<div class="cfrp-summary">
        <h4>🎯 加固效果评估</h4>
        ${eff.recommended ? '<div class="recommend-badge">✅ 推荐采用此加固方案</div>' : '<div class="recommend-badge not-recommended">⚠️ 需进一步评估</div>'}
    </div>`;

    // 加固前后对比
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

    // 成本分析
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

    // 方案说明
    html += `<div class="cfrp-detail">
        <h5>📋 方案详情</h5>
        <p>• 碳纤维层数：${cfg.layer_count}层</p>
        <p>• 碳纤维布宽度：${cfg.width}mm</p>
        <p>• 加固方式：${getModeName(cfg.reinforce_mode)}</p>
        <p>• 材料：高强度碳纤维布(CFRP)，强度${cfg.tensile_strength}MPa</p>
    </div>`;

    resultsDiv.innerHTML = html;
}

function getModeName(mode) {
    const names = {
        'bottom': '底贴式（粘贴于梁底受拉区）',
        'side': '侧贴式（粘贴于梁两侧抗剪）',
        'u_shaped': 'U型包裹（抗弯+抗剪综合加固）'
    };
    return names[mode] || mode;
}

// ============================================
// 虚拟漫游事件绑定
// ============================================
function bindVirtualWalkEvents(state) {
    document.getElementById('btn-start-walk').addEventListener('click', () => {
        startVirtualWalk(state);
    });

    document.getElementById('btn-auto-walk').addEventListener('click', () => {
        toggleAutoWalk(state);
    });

    document.getElementById('btn-exit-walk').addEventListener('click', () => {
        exitVirtualWalk(state);
    });

    document.getElementById('story-close').addEventListener('click', () => {
        closeStoryPopup();
    });
}

// 加载惊险程度信息
async function loadAdventureInfo(state) {
    try {
        const res = await fetch(`/api/sites/${state.currentSiteId}/adventure-info`);
        const data = await res.json();
        
        document.getElementById('adventure-value').textContent = data.adventure_level;
        document.getElementById('adventure-fill').style.width = (data.adventure_level * 10) + '%';
        document.getElementById('walk-tip').textContent = 
            data.first_person_effects.description || '准备好穿越千年古栈道了吗？';
        
        // 根据惊险程度设置颜色
        const fill = document.getElementById('adventure-fill');
        if (data.adventure_level >= 7) {
            fill.style.background = 'linear-gradient(90deg, #ef4444, #f97316)';
        } else if (data.adventure_level >= 5) {
            fill.style.background = 'linear-gradient(90deg, #f59e0b, #f97316)';
        } else {
            fill.style.background = 'linear-gradient(90deg, #10b981, #22c55e)';
        }
    } catch (e) {
        console.warn('Failed to load adventure info:', e);
    }
}

// 开始虚拟漫游
async function startVirtualWalk(state) {
    if (!state.currentSiteId) {
        showToast('请先选择一个栈道遗址', 'warning');
        return;
    }

    // 获取漫游路径
    try {
        const res = await fetch(`/api/sites/${state.currentSiteId}/virtual-walk`);
        const data = await res.json();
        extState.virtualWalk.path = data.path;
        extState.virtualWalk.effects = data.effects;
        extState.virtualWalk.adventureLevel = data.adventure_level;
    } catch (e) {
        showToast('加载漫游路径失败', 'error');
        return;
    }

    // 激活漫游模式
    extState.virtualWalk.active = true;
    extState.virtualWalk.currentWaypointIndex = 0;
    extState.virtualWalk.progress = 0;
    extState.virtualWalk.storyIndex = 0;

    // 隐藏原有控制面板
    document.getElementById('sidebar').style.display = 'none';
    document.getElementById('bottom-panel').style.display = 'none';
    document.querySelectorAll('.ext-panel.active').forEach(p => p.classList.remove('active'));
    
    // 显示漫游控制
    document.getElementById('btn-start-walk').style.display = 'none';
    document.getElementById('btn-auto-walk').style.display = 'inline-block';
    document.getElementById('btn-exit-walk').style.display = 'inline-block';
    document.getElementById('walk-instructions').style.display = 'block';

    // 初始化第一人称控制
    initFirstPersonControls(state);

    showToast('🎬 虚拟漫游已开始！按ESC可随时退出', 'success');
}

// 第一人称控制初始化
let fpControls = null;
let fpVelocity = new THREE.Vector3();
let fpDirection = new THREE.Vector3();
let fpMoveForward = false;
let fpMoveBackward = false;
let fpMoveLeft = false;
let fpMoveRight = false;
let fpPrevTime = performance.now();
let fpAnimationId = null;
let walkBobTime = 0;

function initFirstPersonControls(state) {
    // 保存原有相机位置
    extState.virtualWalk.originalCameraPos = state.camera.position.clone();
    extState.virtualWalk.originalTarget = state.controls.target.clone();
    extState.virtualWalk.originalControlsEnabled = state.controls.enabled;

    // 禁用原有轨道控制
    state.controls.enabled = false;

    // 创建第一人称控制
    fpControls = new PointerLockControls(state.camera, state.renderer.domElement);
    state.scene.add(fpControls.getObject());

    // 设置初始位置到路径起点
    const startWp = extState.virtualWalk.path.waypoints[0];
    fpControls.getObject().position.set(startWp.x, startWp.y, startWp.z);

    // 看向第一个目标点
    if (extState.virtualWalk.path.waypoints.length > 1) {
        const nextWp = extState.virtualWalk.path.waypoints[1];
        state.camera.lookAt(nextWp.look_at_x, nextWp.look_at_y, nextWp.look_at_z);
    }

    // 绑定键盘事件
    const onKeyDown = (event) => {
        switch (event.code) {
            case 'KeyW': case 'ArrowUp': fpMoveForward = true; break;
            case 'KeyS': case 'ArrowDown': fpMoveBackward = true; break;
            case 'KeyA': case 'ArrowLeft': fpMoveLeft = true; break;
            case 'KeyD': case 'ArrowRight': fpMoveRight = true; break;
        }
    };

    const onKeyUp = (event) => {
        switch (event.code) {
            case 'KeyW': case 'ArrowUp': fpMoveForward = false; break;
            case 'KeyS': case 'ArrowDown': fpMoveBackward = false; break;
            case 'KeyA': case 'ArrowLeft': fpMoveLeft = false; break;
            case 'KeyD': case 'ArrowRight': fpMoveRight = false; break;
        }
    };

    document.addEventListener('keydown', onKeyDown);
    document.addEventListener('keyup', onKeyUp);
    extState.virtualWalk._keyHandlers = { onKeyDown, onKeyUp };

    // 锁定指针
    state.renderer.domElement.addEventListener('click', () => {
        fpControls.lock();
    });

    // 指针锁定变化
    fpControls.addEventListener('lock', () => {
        document.getElementById('walk-instructions').style.opacity = '0.5';
    });

    fpControls.addEventListener('unlock', () => {
        document.getElementById('walk-instructions').style.opacity = '1';
    });

    // 应用特效参数
    const effects = extState.virtualWalk.effects || {};
    state.camera.fov = startWp.fov || 75;
    state.camera.updateProjectionMatrix();

    // 开始动画循环
    fpPrevTime = performance.now();
    animateFirstPerson(state);

    // 自动播放故事点
    scheduleStoryPoints(state);
}

// 第一人称动画循环
function animateFirstPerson(state) {
    if (!extState.virtualWalk.active) return;

    fpAnimationId = requestAnimationFrame(() => animateFirstPerson(state));

    const time = performance.now();
    const delta = (time - fpPrevTime) / 1000;
    fpPrevTime = time;

    // 自动漫游
    if (extState.virtualWalk.autoPlay) {
        autoWalkStep(state, delta);
    } else {
        // 手动控制移动
        const effects = extState.virtualWalk.effects || {};
        const baseSpeed = 2.0; // 基础速度
        const bobAmp = effects.headBobAmp || 0.04;

        fpVelocity.x -= fpVelocity.x * 10.0 * delta;
        fpVelocity.z -= fpVelocity.z * 10.0 * delta;

        fpDirection.z = Number(fpMoveForward) - Number(fpMoveBackward);
        fpDirection.x = Number(fpMoveRight) - Number(fpMoveLeft);
        fpDirection.normalize();

        if (fpMoveForward || fpMoveBackward || fpMoveLeft || fpMoveRight) {
            fpVelocity.z -= fpDirection.z * baseSpeed * delta * 50;
            fpVelocity.x -= fpDirection.x * baseSpeed * delta * 50;
            
            // 行走时的头部晃动
            walkBobTime += delta * 4;
            const bobOffset = Math.sin(walkBobTime) * bobAmp;
            fpControls.getObject().position.y += bobOffset * delta * 10;
        }

        fpControls.moveRight(-fpVelocity.x * delta);
        fpControls.moveForward(-fpVelocity.z * delta);
    }

    // 检查故事点触发
    checkStoryTriggers(state);
}

// 自动漫游步进
function autoWalkStep(state, delta) {
    const path = extState.virtualWalk.path;
    if (!path || extState.virtualWalk.currentWaypointIndex >= path.waypoints.length - 1) {
        extState.virtualWalk.autoPlay = false;
        return;
    }

    const currentIndex = extState.virtualWalk.currentWaypointIndex;
    const currentWp = path.waypoints[currentIndex];
    const nextWp = path.waypoints[currentIndex + 1];

    // 计算移动速度
    const speed = currentWp.move_speed || 1.5;
    
    // 插值进度
    extState.virtualWalk.progress += delta * speed * 0.1;
    if (extState.virtualWalk.progress >= 1.0) {
        extState.virtualWalk.progress = 0;
        extState.virtualWalk.currentWaypointIndex++;
        return;
    }

    // 平滑插值位置
    const t = extState.virtualWalk.progress;
    const pos = fpControls.getObject().position;
    pos.x = THREE.MathUtils.lerp(currentWp.x, nextWp.x, t);
    pos.y = THREE.MathUtils.lerp(currentWp.y, nextWp.y, t);
    pos.z = THREE.MathUtils.lerp(currentWp.z, nextWp.z, t);

    // 平滑插值视角
    const lookAt = new THREE.Vector3(
        THREE.MathUtils.lerp(currentWp.look_at_x, nextWp.look_at_x, t),
        THREE.MathUtils.lerp(currentWp.look_at_y, nextWp.look_at_y, t),
        THREE.MathUtils.lerp(currentWp.look_at_z, nextWp.look_at_z, t)
    );
    state.camera.lookAt(lookAt);

    // 应用视野
    const fov = THREE.MathUtils.lerp(currentWp.fov || 75, nextWp.fov || 75, t);
    if (Math.abs(state.camera.fov - fov) > 0.5) {
        state.camera.fov = fov;
        state.camera.updateProjectionMatrix();
    }

    // 窄道效果
    const effects = extState.virtualWalk.effects || {};
    const isNarrow = currentWp.is_narrow || nextWp.is_narrow;
    if (isNarrow) {
        // 添加轻微相机震动
        const shake = effects.cameraShake || 0.01;
        pos.x += (Math.random() - 0.5) * shake;
        pos.y += (Math.random() - 0.5) * shake;
    }
}

// 切换自动漫游
function toggleAutoWalk(state) {
    extState.virtualWalk.autoPlay = !extState.virtualWalk.autoPlay;
    const btn = document.getElementById('btn-auto-walk');
    if (extState.virtualWalk.autoPlay) {
        btn.textContent = '⏸️ 暂停漫游';
        showToast('▶️ 自动漫游已开启', 'success');
    } else {
        btn.textContent = '▶️ 自动漫游';
        showToast('⏸️ 自动漫游已暂停', 'info');
    }
}

// 故事点调度
function scheduleStoryPoints(state) {
    const stories = extState.virtualWalk.path?.story_points || [];
    stories.forEach((story, index) => {
        setTimeout(() => {
            if (extState.virtualWalk.active) {
                showStoryPopup(story);
            }
        }, story.time_offset * 1000);
    });
}

// 检查故事点触发（按进度）
function checkStoryTriggers(state) {
    // 简化版本：由scheduleStoryPoints处理
}

// 显示故事弹窗
function showStoryPopup(story) {
    extState.virtualWalk.showStory = true;
    extState.virtualWalk.currentStory = story;
    
    document.getElementById('story-title').textContent = story.title;
    document.getElementById('story-text').textContent = story.content;
    document.getElementById('story-popup').style.display = 'flex';
    
    // 暂停自动漫游
    if (extState.virtualWalk.autoPlay) {
        extState.virtualWalk.autoPlay = false;
        document.getElementById('btn-auto-walk').textContent = '▶️ 自动漫游';
    }
}

// 关闭故事弹窗
function closeStoryPopup() {
    extState.virtualWalk.showStory = false;
    document.getElementById('story-popup').style.display = 'none';
}

// 退出虚拟漫游
function exitVirtualWalk(state) {
    extState.virtualWalk.active = false;
    extState.virtualWalk.autoPlay = false;

    // 停止动画
    if (fpAnimationId) {
        cancelAnimationFrame(fpAnimationId);
        fpAnimationId = null;
    }

    // 清理事件监听
    if (extState.virtualWalk._keyHandlers) {
        document.removeEventListener('keydown', extState.virtualWalk._keyHandlers.onKeyDown);
        document.removeEventListener('keyup', extState.virtualWalk._keyHandlers.onKeyUp);
    }

    // 销毁第一人称控制
    if (fpControls) {
        fpControls.dispose();
        state.scene.remove(fpControls.getObject());
        fpControls = null;
    }

    // 恢复原有相机和控制
    if (extState.virtualWalk.originalCameraPos) {
        state.camera.position.copy(extState.virtualWalk.originalCameraPos);
        state.controls.target.copy(extState.virtualWalk.originalTarget);
        state.camera.fov = 55;
        state.camera.updateProjectionMatrix();
    }
    state.controls.enabled = extState.virtualWalk.originalControlsEnabled !== false;

    // 恢复UI
    document.getElementById('sidebar').style.display = 'block';
    document.getElementById('bottom-panel').style.display = 'block';
    document.getElementById('btn-start-walk').style.display = 'inline-block';
    document.getElementById('btn-auto-walk').style.display = 'none';
    document.getElementById('btn-exit-walk').style.display = 'none';
    document.getElementById('walk-instructions').style.display = 'none';
    document.getElementById('story-popup').style.display = 'none';

    // 重置移动状态
    fpMoveForward = fpMoveBackward = fpMoveLeft = fpMoveRight = false;

    showToast('👋 已退出虚拟漫游模式', 'info');
}

// Toast通知（复用现有或简易实现）
function showToast(message, type = 'info') {
    // 尝试调用全局toast，如果不存在则使用简易版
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

// 添加动画样式
const style = document.createElement('style');
style.textContent = `
@keyframes slideIn { from { transform: translateX(100%); opacity: 0; } }
@keyframes slideOut { to { transform: translateX(100%); opacity: 0; } }
`;
document.head.appendChild(style);
