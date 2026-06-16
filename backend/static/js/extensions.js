// ============================================
// 前端扩展功能入口文件
// 四个独立组件：栈道形式对比、跨时代对比、碳纤维加固、虚拟漫游
// ============================================

import * as THREE from 'three';
import { PointerLockControls } from 'three/addons/controls/PointerLockControls.js';

import * as formComparator from './components/formComparator.js';
import * as eraComparator from './components/eraComparator.js';
import * as retrofitSimulator from './components/retrofitSimulator.js';
import * as vrPlankRoad from './components/vrPlankRoad.js';

export const extState = {
    activeTab: null,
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

export function initExtensions(state) {
    setupExtensionButtons(state);
    setupExtensionPanels(state);
}

function setupExtensionButtons(state) {
    const sidebar = document.querySelector('.sidebar-content');
    if (!sidebar) return;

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

    extSection.querySelectorAll('.ext-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const extType = btn.dataset.ext;
            toggleExtension(state, extType);
        });
    });
}

function setupExtensionPanels(state) {
    const app = document.getElementById('app');
    if (!app) return;

    const panelsContainer = document.createElement('div');
    panelsContainer.id = 'extension-panels';

    panelsContainer.innerHTML =
        formComparator.plankComparePanelHTML +
        eraComparator.panelHTML +
        retrofitSimulator.panelHTML +
        vrPlankRoad.getPanelHTML();
    
    app.appendChild(panelsContainer);

    panelsContainer.querySelectorAll('.ext-close-btn[data-close]').forEach(btn => {
        btn.addEventListener('click', () => {
            const extType = btn.dataset.close;
            closeExtension(state, extType);
        });
    });

    formComparator.init(state);
    eraComparator.init(state);
    retrofitSimulator.init(state);
    vrPlankRoad.init(state);
}

function toggleExtension(state, extType) {
    document.querySelectorAll('.ext-panel.active').forEach(p => {
        p.classList.remove('active');
    });
    
    const panel = document.getElementById(`panel-${extType}`);
    if (!panel) return;

    if (extState.activeTab === extType) {
        panel.classList.remove('active');
        extState.activeTab = null;
    } else {
        panel.classList.add('active');
        extState.activeTab = extType;
        
        if (extType === 'virtual-walk' && state.currentSiteId) {
            vrPlankRoad.loadAdventureInfo(state);
        }
    }
}

function closeExtension(state, extType) {
    const panel = document.getElementById(`panel-${extType}`);
    if (panel) {
        panel.classList.remove('active');
    }
    if (extState.activeTab === extType) {
        extState.activeTab = null;
    }
    
    if (extType === 'virtual-walk' && extState.virtualWalk.active) {
        vrPlankRoad.exitWalk(state);
    }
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

const style = document.createElement('style');
style.textContent = `
@keyframes slideIn { from { transform: translateX(100%); opacity: 0; } }
@keyframes slideOut { to { transform: translateX(100%); opacity: 0; } }
`;
document.head.appendChild(style);

export {
    formComparator,
    eraComparator,
    retrofitSimulator,
    vrPlankRoad,
    showToast
};
