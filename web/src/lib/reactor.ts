// 배경의 원자로. 상태에 따라 빛의 색이 바뀌고, 어두운 테마에서만 그린다. 화면만 그리고 통신하지 않는다.
import FRAG from './reactor.frag';

export type ReactorState = 'default' | 'pending' | 'success' | 'error';

// 빛의 색(0~1 RGB)과 회전 속도
const LOOK: Record<ReactorState, { arc: number[]; css: string; speed: number }> = {
  default: { arc: [0.16, 0.62, 1.0], css: '#7fd0ff', speed: 0.5 },
  pending: { arc: [0.2, 0.74, 1.0], css: '#9adfff', speed: 1.6 },
  success: { arc: [0.1, 0.92, 0.58], css: '#6fe9ba', speed: 0.5 },
  error: { arc: [1.0, 0.17, 0.07], css: '#ff7a5e', speed: 0.2 },
};

const VERT = 'attribute vec2 p;void main(){gl_Position=vec4(p,0.,1.);}';
const UNIFORMS = [
  'uRes',
  'uCenter',
  'uTilt',
  'uRadius',
  'uTime',
  'uSpin',
  'uFlow',
  'uPower',
  'uBurst',
  'uDim',
  'uArc',
] as const;

const root = document.documentElement;
const still = window.matchMedia('(prefers-reduced-motion: reduce)');

let state: ReactorState = 'default';
let view: 'login' | 'app' = 'app';
let wake = () => {};
let burst = 0;

export function reactorIcon(of: ReactorState): string {
  const { css: color } = LOOK[of];
  const coils = Array.from(
    { length: 10 },
    (_, i) =>
      `<rect x="29" y="7.5" width="6" height="11" rx="1.6" transform="rotate(${i * 36} 32 32)" fill="url(#c)"/>`,
  ).join('');
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><defs><linearGradient id="m" x2="1" y2="1"><stop stop-color="#77828d"/><stop offset=".45" stop-color="#20262d"/><stop offset="1" stop-color="#59636e"/></linearGradient><linearGradient id="c" x2="1"><stop stop-color="#7d4022"/><stop offset=".5" stop-color="#f0b387"/><stop offset="1" stop-color="#7d4022"/></linearGradient><radialGradient id="g"><stop offset=".35" stop-color="#fff"/><stop offset="1" stop-color="${color}"/></radialGradient></defs><circle cx="32" cy="32" r="30" fill="#0a0d11" stroke="url(#m)" stroke-width="4"/><circle cx="32" cy="32" r="19" fill="none" stroke="${color}" stroke-width="5"/>${coils}<circle cx="32" cy="32" r="10" fill="url(#g)"/></svg>`;
}

export function setReactorState(next: ReactorState) {
  if (state === 'pending' && next !== 'pending' && next !== 'default' && !still.matches) {
    burst = 0.001; // 끝나는 순간 파동이 퍼진다
  }
  state = next;
  wake();
}

export function setReactorView(next: 'login' | 'app') {
  view = next;
  root.dataset.arcView = next;
  wake();
}

export function startReactor() {
  const stage = document.createElement('div');
  stage.id = 'arc-stage';
  stage.setAttribute('aria-hidden', 'true');
  const canvas = document.createElement('canvas');
  stage.append(canvas);
  document.body.prepend(stage);

  let gl: WebGLRenderingContext | null = null;
  let u: Partial<Record<(typeof UNIFORMS)[number], WebGLUniformLocation | null>> = {};

  function setup(): boolean {
    gl = canvas.getContext('webgl', { alpha: false, antialias: false, powerPreference: 'high-performance' });
    if (!gl) {
      return false;
    }
    const program = gl.createProgram();
    for (const [type, src] of [
      [gl.VERTEX_SHADER, VERT],
      [gl.FRAGMENT_SHADER, FRAG],
    ] as const) {
      const shader = gl.createShader(type)!;
      gl.shaderSource(shader, src);
      gl.compileShader(shader);
      if (gl.getShaderParameter(shader, gl.COMPILE_STATUS) !== true) {
        return false;
      }
      gl.attachShader(program, shader);
    }
    gl.linkProgram(program);
    if (gl.getProgramParameter(program, gl.LINK_STATUS) !== true) {
      return false;
    }
    gl.useProgram(program);
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    const at = gl.getAttribLocation(program, 'p');
    gl.enableVertexAttribArray(at);
    gl.vertexAttribPointer(at, 2, gl.FLOAT, false, 0, 0);
    u = Object.fromEntries(UNIFORMS.map((n) => [n, gl!.getUniformLocation(program, n)]));
    return true;
  }

  let quality = Math.min(Math.max(window.devicePixelRatio || 1, 1.25), 1.6);
  let raf = 0;
  let last = 0;
  let slow = 0;
  let time = 0;
  let spin = 0;
  let flow = 0;
  let lite = false; // 해상도를 끝까지 낮춰도 느린 기기: 안쪽 화면에서는 멈춘 장면을 쓴다
  let speed = LOOK.default.speed;
  let power = still.matches ? 1 : 0;
  const arc = [...LOOK.default.arc];
  const pointer = [0, 0];
  const lean = [0, 0];

  // 화면마다 원자로가 놓이는 자리: 가로·세로 위치, 반지름, 기울기, 밝기
  function placement() {
    const w = window.innerWidth;
    const h = window.innerHeight;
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

  function draw(fine: boolean) {
    if (!gl) {
      return;
    }
    // 멈춰 둘 장면은 한 번만 그리므로 촘촘하게(최대 약 700만 화소), 계속 움직이는 안쪽 화면의 배경은 가볍게 그린다
    const area = window.innerWidth * window.innerHeight;
    let scale = view === 'login' ? quality : Math.min(quality, 1.25);
    if (fine) {
      scale = Math.max(quality, Math.min(2, Math.sqrt(7e6 / area)));
    }
    const w = Math.max(1, Math.round(window.innerWidth * scale));
    const h = Math.max(1, Math.round(window.innerHeight * scale));
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
    }
    const at = placement();
    gl.viewport(0, 0, w, h);
    gl.uniform2f(u.uRes!, w, h);
    gl.uniform2f(u.uCenter!, at.x * scale, h - at.y * scale);
    gl.uniform1f(u.uRadius!, at.r * scale);
    gl.uniform2f(
      u.uTilt!,
      at.tilt[0] + lean[0] * 0.16 + Math.sin(time * 0.31) * 0.07,
      at.tilt[1] + lean[1] * 0.12 + Math.sin(time * 0.23 + 1) * 0.045,
    );
    gl.uniform1f(u.uTime!, time);
    gl.uniform1f(u.uSpin!, spin);
    gl.uniform1f(u.uFlow!, flow);
    gl.uniform1f(u.uPower!, power);
    gl.uniform1f(u.uBurst!, burst);
    gl.uniform1f(u.uDim!, at.dim);
    gl.uniform3fv(u.uArc!, arc);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  }

  const settled = () => power >= 1 && burst === 0 && arc.every((v, i) => Math.abs(v - LOOK[state].arc[i]) < 0.004);

  function run() {
    if (raf !== 0 || !gl || document.hidden || root.dataset.theme !== 'dark') {
      return;
    }
    if (still.matches) {
      power = 1;
      burst = 0;
      arc.splice(0, 3, ...LOOK[state].arc);
      draw(true);
      return;
    }

    raf = requestAnimationFrame(frame);
  }

  function frame(now: number) {
    raf = 0;
    const login = view === 'login';
    const gap = now - last;
    // 안쪽 화면의 배경은 초당 30장이면 충분하다
    if (!login && gap < 28) {
      raf = requestAnimationFrame(frame);
      return;
    }
    last = now;
    const dt = Math.min(gap / 1000, 0.05);
    const look = LOOK[state];
    time += dt;
    speed += (look.speed - speed) * Math.min(1, dt * 2);
    spin = (spin + speed * dt) % 12.5663706;
    flow = (flow + (0.5 + speed * 1.6) * dt) % 6.2831853;
    for (let i = 0; i < 3; i++) {
      arc[i] += (look.arc[i] - arc[i]) * Math.min(1, dt * 3.5);
    }
    for (let i = 0; i < 2; i++) {
      lean[i] += (pointer[i] - lean[i]) * Math.min(1, dt * 3);
    }
    power = Math.min(1, power + dt / 1.6);
    if (burst > 0) {
      burst = burst + dt / 1.7 >= 1 ? 0 : burst + dt / 1.7;
    }
    // 느린 기기에서는 해상도를 낮춰 부드러움을 지킨다
    if (gap < 400) {
      slow = gap > (login ? 24 : 48) ? slow + 1 : Math.max(0, slow - 0.5);
    }
    if (slow > 14) {
      if (quality > 0.5) {
        quality = Math.max(0.5, Math.min(quality, login ? quality : 1.25) * 0.8);
      } else {
        lite = true;
      }
      slow = 0;
    }
    const moving = !lite || login || state === 'pending' || !settled();
    draw(!moving);
    if (moving) {
      run();
    }
  }

  wake = () => {
    if (raf === 0) {
      last = performance.now();
    }
    run();
  };

  window.addEventListener(
    'pointermove',
    (e) => {
      pointer[0] = (e.clientX / window.innerWidth) * 2 - 1;
      pointer[1] = (e.clientY / window.innerHeight) * 2 - 1;
    },
    { passive: true },
  );
  window.addEventListener('resize', () => wake());
  document.addEventListener('visibilitychange', () => wake());
  still.addEventListener('change', () => wake());
  canvas.addEventListener('webglcontextlost', (e) => {
    e.preventDefault();
    cancelAnimationFrame(raf);
    raf = 0;
    gl = null;
  });
  canvas.addEventListener('webglcontextrestored', () => {
    if (setup()) {
      wake();
    }
  });
  new MutationObserver(() => wake()).observe(root, { attributes: true, attributeFilter: ['data-theme'] });

  if (!setup()) {
    gl = null;
    root.dataset.arcFlat = '';
  }
  wake();
}
