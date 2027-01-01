import { createReactor, type ReactorState } from '../../../graphics/arc-reactor.js';

export { reactorIcon, type ReactorState } from '../../../graphics/arc-reactor.js';

let state: ReactorState = 'default';
let view: 'login' | 'app' = 'app';
let reactor: ReturnType<typeof createReactor> | undefined;

export function setReactorState(next: ReactorState) {
  state = next;
  reactor?.setState(next);
}

export function setReactorView(next: 'login' | 'app') {
  view = next;
  document.documentElement.dataset.arcView = next;
  reactor?.setInteractive(view === 'login');
}

function layout(w: number, h: number) {
  if (view === 'login') {
    if (w < 768) {
      return { x: w * 0.5, y: h * 0.33, r: Math.min(w * 0.46, h * 0.26), tilt: [0.3, 0.28], dim: 1 };
    }
    return { x: w * 0.34, y: h * 0.5, r: Math.min(h * 0.45, w * 0.285), tilt: [0.5, 0.2], dim: 1 };
  }
  if (w < 768) {
    return { x: w * 0.86, y: h * 0.9, r: w * 0.72, tilt: [-0.5, 0.42], dim: 0.3 };
  }
  return { x: w * 0.95, y: h * 0.9, r: Math.max(h * 0.62, w * 0.3), tilt: [-0.55, 0.42], dim: 0.42 };
}

export function startReactor() {
  if (reactor) return;
  const root = document.documentElement;
  const stage = document.createElement('div');
  stage.id = 'arc-stage';
  stage.setAttribute('aria-hidden', 'true');
  document.body.prepend(stage);
  reactor = createReactor(stage, { state, layout, pointerTarget: window, interactive: view === 'login' });
  const sync = () => reactor?.setPaused(root.dataset.theme !== 'dark');
  new MutationObserver(sync).observe(root, { attributes: true, attributeFilter: ['data-theme'] });
  sync();
}
