import * as THREE from 'three';
import { PointerLockControls } from 'three/addons/controls/PointerLockControls.js';

const state = {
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

const panelHTML = `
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

export function getPanelHTML() {
    return panelHTML;
}

export function init(appState) {
    bindVirtualWalkEvents(appState);
}

function bindVirtualWalkEvents(appState) {
    document.getElementById('btn-start-walk').addEventListener('click', () => {
        startWalk(appState);
    });

    document.getElementById('btn-auto-walk').addEventListener('click', () => {
        toggleAutoWalk(appState);
    });

    document.getElementById('btn-exit-walk').addEventListener('click', () => {
        exitWalk(appState);
    });

    document.getElementById('story-close').addEventListener('click', () => {
        closeStoryPopup();
    });
}

async function loadAdventureInfo(appState) {
    try {
        const res = await fetch(`/api/sites/${appState.currentSiteId}/adventure-info`);
        const data = await res.json();
        
        document.getElementById('adventure-value').textContent = data.adventure_level;
        document.getElementById('adventure-fill').style.width = (data.adventure_level * 10) + '%';
        document.getElementById('walk-tip').textContent = 
            data.first_person_effects.description || '准备好穿越千年古栈道了吗？';
        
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

export async function startWalk(appState) {
    if (!appState.currentSiteId) {
        showToast('请先选择一个栈道遗址', 'warning');
        return;
    }

    try {
        const res = await fetch(`/api/sites/${appState.currentSiteId}/virtual-walk`);
        const data = await res.json();
        state.virtualWalk.path = data.path;
        state.virtualWalk.effects = data.effects;
        state.virtualWalk.adventureLevel = data.adventure_level;
    } catch (e) {
        showToast('加载漫游路径失败', 'error');
        return;
    }

    state.virtualWalk.active = true;
    state.virtualWalk.currentWaypointIndex = 0;
    state.virtualWalk.progress = 0;
    state.virtualWalk.storyIndex = 0;

    document.getElementById('sidebar').style.display = 'none';
    document.getElementById('bottom-panel').style.display = 'none';
    document.querySelectorAll('.ext-panel.active').forEach(p => p.classList.remove('active'));
    
    document.getElementById('btn-start-walk').style.display = 'none';
    document.getElementById('btn-auto-walk').style.display = 'inline-block';
    document.getElementById('btn-exit-walk').style.display = 'inline-block';
    document.getElementById('walk-instructions').style.display = 'block';

    initFirstPersonControls(appState);

    showToast('🎬 虚拟漫游已开始！按ESC可随时退出', 'success');
}

function initFirstPersonControls(appState) {
    state.virtualWalk.originalCameraPos = appState.camera.position.clone();
    state.virtualWalk.originalTarget = appState.controls.target.clone();
    state.virtualWalk.originalControlsEnabled = appState.controls.enabled;

    appState.controls.enabled = false;

    fpControls = new PointerLockControls(appState.camera, appState.renderer.domElement);
    appState.scene.add(fpControls.getObject());

    const startWp = state.virtualWalk.path.waypoints[0];
    fpControls.getObject().position.set(startWp.x, startWp.y, startWp.z);

    if (state.virtualWalk.path.waypoints.length > 1) {
        const nextWp = state.virtualWalk.path.waypoints[1];
        appState.camera.lookAt(nextWp.look_at_x, nextWp.look_at_y, nextWp.look_at_z);
    }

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
    state.virtualWalk._keyHandlers = { onKeyDown, onKeyUp };

    appState.renderer.domElement.addEventListener('click', () => {
        fpControls.lock();
    });

    fpControls.addEventListener('lock', () => {
        document.getElementById('walk-instructions').style.opacity = '0.5';
    });

    fpControls.addEventListener('unlock', () => {
        document.getElementById('walk-instructions').style.opacity = '1';
    });

    const effects = state.virtualWalk.effects || {};
    appState.camera.fov = startWp.fov || 75;
    appState.camera.updateProjectionMatrix();

    fpPrevTime = performance.now();
    animateFirstPerson(appState);

    scheduleStoryPoints(appState);
}

function animateFirstPerson(appState) {
    if (!state.virtualWalk.active) return;

    fpAnimationId = requestAnimationFrame(() => animateFirstPerson(appState));

    const time = performance.now();
    const delta = (time - fpPrevTime) / 1000;
    fpPrevTime = time;

    if (state.virtualWalk.autoPlay) {
        autoWalkStep(appState, delta);
    } else {
        const effects = state.virtualWalk.effects || {};
        const baseSpeed = 2.0;
        const bobAmp = effects.headBobAmp || 0.04;

        fpVelocity.x -= fpVelocity.x * 10.0 * delta;
        fpVelocity.z -= fpVelocity.z * 10.0 * delta;

        fpDirection.z = Number(fpMoveForward) - Number(fpMoveBackward);
        fpDirection.x = Number(fpMoveRight) - Number(fpMoveLeft);
        fpDirection.normalize();

        if (fpMoveForward || fpMoveBackward || fpMoveLeft || fpMoveRight) {
            fpVelocity.z -= fpDirection.z * baseSpeed * delta * 50;
            fpVelocity.x -= fpDirection.x * baseSpeed * delta * 50;
            
            walkBobTime += delta * 4;
            const bobOffset = Math.sin(walkBobTime) * bobAmp;
            fpControls.getObject().position.y += bobOffset * delta * 10;
        }

        fpControls.moveRight(-fpVelocity.x * delta);
        fpControls.moveForward(-fpVelocity.z * delta);
    }

    checkStoryTriggers(appState);
}

function autoWalkStep(appState, delta) {
    const path = state.virtualWalk.path;
    if (!path || state.virtualWalk.currentWaypointIndex >= path.waypoints.length - 1) {
        state.virtualWalk.autoPlay = false;
        return;
    }

    const currentIndex = state.virtualWalk.currentWaypointIndex;
    const currentWp = path.waypoints[currentIndex];
    const nextWp = path.waypoints[currentIndex + 1];

    const speed = currentWp.move_speed || 1.5;
    
    state.virtualWalk.progress += delta * speed * 0.1;
    if (state.virtualWalk.progress >= 1.0) {
        state.virtualWalk.progress = 0;
        state.virtualWalk.currentWaypointIndex++;
        return;
    }

    const t = state.virtualWalk.progress;
    const pos = fpControls.getObject().position;
    pos.x = THREE.MathUtils.lerp(currentWp.x, nextWp.x, t);
    pos.y = THREE.MathUtils.lerp(currentWp.y, nextWp.y, t);
    pos.z = THREE.MathUtils.lerp(currentWp.z, nextWp.z, t);

    const lookAt = new THREE.Vector3(
        THREE.MathUtils.lerp(currentWp.look_at_x, nextWp.look_at_x, t),
        THREE.MathUtils.lerp(currentWp.look_at_y, nextWp.look_at_y, t),
        THREE.MathUtils.lerp(currentWp.look_at_z, nextWp.look_at_z, t)
    );
    appState.camera.lookAt(lookAt);

    const fov = THREE.MathUtils.lerp(currentWp.fov || 75, nextWp.fov || 75, t);
    if (Math.abs(appState.camera.fov - fov) > 0.5) {
        appState.camera.fov = fov;
        appState.camera.updateProjectionMatrix();
    }

    const effects = state.virtualWalk.effects || {};
    const isNarrow = currentWp.is_narrow || nextWp.is_narrow;
    if (isNarrow) {
        const shake = effects.cameraShake || 0.01;
        pos.x += (Math.random() - 0.5) * shake;
        pos.y += (Math.random() - 0.5) * shake;
    }
}

function toggleAutoWalk(appState) {
    state.virtualWalk.autoPlay = !state.virtualWalk.autoPlay;
    const btn = document.getElementById('btn-auto-walk');
    if (state.virtualWalk.autoPlay) {
        btn.textContent = '⏸️ 暂停漫游';
        showToast('▶️ 自动漫游已开启', 'success');
    } else {
        btn.textContent = '▶️ 自动漫游';
        showToast('⏸️ 自动漫游已暂停', 'info');
    }
}

function scheduleStoryPoints(appState) {
    const stories = state.virtualWalk.path?.story_points || [];
    stories.forEach((story, index) => {
        setTimeout(() => {
            if (state.virtualWalk.active) {
                showStoryPopup(story);
            }
        }, story.time_offset * 1000);
    });
}

function checkStoryTriggers(appState) {
}

function showStoryPopup(story) {
    state.virtualWalk.showStory = true;
    state.virtualWalk.currentStory = story;
    
    document.getElementById('story-title').textContent = story.title;
    document.getElementById('story-text').textContent = story.content;
    document.getElementById('story-popup').style.display = 'flex';
    
    if (state.virtualWalk.autoPlay) {
        state.virtualWalk.autoPlay = false;
        document.getElementById('btn-auto-walk').textContent = '▶️ 自动漫游';
    }
}

function closeStoryPopup() {
    state.virtualWalk.showStory = false;
    document.getElementById('story-popup').style.display = 'none';
}

export function exitWalk(appState) {
    state.virtualWalk.active = false;
    state.virtualWalk.autoPlay = false;

    if (fpAnimationId) {
        cancelAnimationFrame(fpAnimationId);
        fpAnimationId = null;
    }

    if (state.virtualWalk._keyHandlers) {
        document.removeEventListener('keydown', state.virtualWalk._keyHandlers.onKeyDown);
        document.removeEventListener('keyup', state.virtualWalk._keyHandlers.onKeyUp);
    }

    if (fpControls) {
        fpControls.dispose();
        appState.scene.remove(fpControls.getObject());
        fpControls = null;
    }

    if (state.virtualWalk.originalCameraPos) {
        appState.camera.position.copy(state.virtualWalk.originalCameraPos);
        appState.controls.target.copy(state.virtualWalk.originalTarget);
        appState.camera.fov = 55;
        appState.camera.updateProjectionMatrix();
    }
    appState.controls.enabled = state.virtualWalk.originalControlsEnabled !== false;

    document.getElementById('sidebar').style.display = 'block';
    document.getElementById('bottom-panel').style.display = 'block';
    document.getElementById('btn-start-walk').style.display = 'inline-block';
    document.getElementById('btn-auto-walk').style.display = 'none';
    document.getElementById('btn-exit-walk').style.display = 'none';
    document.getElementById('walk-instructions').style.display = 'none';
    document.getElementById('story-popup').style.display = 'none';

    fpMoveForward = fpMoveBackward = fpMoveLeft = fpMoveRight = false;

    showToast('👋 已退出虚拟漫游模式', 'info');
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

export { loadAdventureInfo };
