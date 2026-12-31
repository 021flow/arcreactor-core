// 원자로 셰이더: 거리 함수(SDF)로 만든 입체를 빛과 반사까지 계산해 그린다.
export default `
precision highp float;
uniform vec2 uRes, uCenter, uTilt;
uniform float uRadius, uTime, uSpin, uFlow, uPower, uBurst, uDim;
uniform vec3 uArc;
#define TAU 6.2831853
float matId;

float box2(vec2 p, vec2 b, float r){ vec2 q = abs(p) - b + r; return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r; }
float hash(float n){ return fract(sin(n * 127.1) * 43758.5453); }
float hash2(vec2 p){ return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453); }
float rep(float a, float n){ float s = TAU / n; return a - s * floor(a / s + .5); }
mat2 rot(float a){ float c = cos(a), s = sin(a); return mat2(c, -s, s, c); }
void add(inout float d, float v, float id){ if (v < d) { d = v; matId = id; } }

float scene(vec3 p){
  float r = length(p.xy), a = atan(p.y, p.x), z = p.z, d = 1e3;
  matId = 0.;

  // 몸체: 계단진 티타늄 고리
  float h = box2(vec2(r - 1.02, z), vec2(.10, .15), .022);
  h = min(h, box2(vec2(r - 1.09, z + .05), vec2(.10, .075), .018));
  h = min(h, box2(vec2(r - .925, z + .05), vec2(.03, .10), .010));
  h = max(h, -box2(vec2(r - 1.02, z - .15), vec2(.010, .012), .003));
  add(d, h, 1.);
  // 나사
  float sa = rep(a + .105, 30.);
  vec2 sp = vec2(r - 1.075, sa * 1.075);
  float sc = max(length(sp) - .0165, abs(z - .15) - .012);
  sc = max(sc, -box2(vec2(sp.x, z - .162), vec2(.0035, .008), .001));
  add(d, sc, 2.);
  // 샴페인 골드 고정쇠
  float ca = rep(a, 10.);
  vec3 cq = abs(vec3(r - 1.035, ca * r, z)) - vec3(.128, .042, .168);
  float cl = length(max(cq + .016, 0.)) - .016;
  cl = max(cl, -(length(vec2(r - 1.035, ca * r)) - .014 + max(0., .12 - z)));
  add(d, cl, 8.);
  // 바닥판
  add(d, max(abs(z + .19) - .02, r - .98), 7.);
  // 빛나는 관
  add(d, length(vec2(r - .70, z)) - .066, 4.);
  // 구리 코일: 감긴 선의 골까지
  float al = rep(a + TAU / 20., 10.);
  vec2 q = vec2(r - .70, z);
  float wire = abs(sin(al * 82.));
  float co = box2(q, vec2(.122, .112), .05) + .007 - .010 * wire;
  co = max(co, (abs(al) - .196) * r);
  add(d, co * .8, 3.);
  float fl = max(box2(q, vec2(.146, .136), .036), (abs(abs(al) - .208) - .0125) * r - .002);
  fl = max(fl, -box2(q, vec2(.10, .09), .03));
  add(d, fl, 2.);
  // 안쪽 고리 두 개와 받침살
  float ir = box2(vec2(r - .485, z), vec2(.036, .115), .010);
  ir = max(ir, -box2(vec2(r - .485, z - .115), vec2(.007, .02), .002));
  add(d, ir, 1.);
  add(d, box2(vec2(r - .305, z + .01), vec2(.024, .085), .009), 8.);
  float spk = rep(a + .3, 5.);
  add(d, length(max(abs(vec3(r - .395, spk * r, z + .05)) - vec3(.09, .011, .022), 0.)) - .006, 2.);
  // 회전자
  float ra = a + uSpin;
  float seg = rep(ra, 3.);
  float ro = max(box2(vec2(r - .395, z - .03), vec2(.034, .012), .006), (abs(seg) - .82) * r);
  add(d, ro, 6.);
  // 코어 렌즈
  add(d, (length(p * vec3(1., 1., 1.7)) - .262) / 1.7, 5.);
  return d;
}

vec3 normalAt(vec3 p){
  vec2 e = vec2(1., -1.) * .0011;
  return normalize(e.xyy * scene(p + e.xyy) + e.yyx * scene(p + e.yyx) + e.yxy * scene(p + e.yxy) + e.xxx * scene(p + e.xxx));
}

// 스튜디오 조명: 큰 소프트박스 하나, 가는 띠 조명 둘
vec3 studio(vec3 d, float rough){
  float w = .03 + rough * .5;
  float key = smoothstep(-w, w, .34 - abs(d.x + .42)) * smoothstep(-w, w, .26 - abs(d.y - .62));
  float strip = smoothstep(-w, w, .035 + rough * .05 - abs(d.x - .66 + d.y * .18)) * smoothstep(-.3, .3, d.z);
  float low = smoothstep(-w, w, .04 - abs(d.y + .74));
  vec3 c = vec3(1., .97, .93) * key * 1.05 + vec3(.72, .85, 1.) * strip * 1.5 + vec3(1., .78, .58) * low * .4;
  return c + vec3(.006, .008, .011) + vec3(.020, .025, .032) * smoothstep(-.4, 1., d.y);
}

// 관을 따라 도는 두 갈래의 밝은 물결
float chase(float a){ float c = .5 + .5 * cos(2. * a + uFlow); return .26 + 1.25 * c * c * c; }
float gapMask(float a){ return smoothstep(.205, .285, abs(rep(a + TAU / 20., 10.))); }

void main(){
  vec2 uv = (gl_FragCoord.xy - uCenter) / uRadius;
  float breath = 1. + .035 * sin(uTime * 1.5) + .012 * sin(uTime * 11.);
  float pw = uPower * breath;
  mat3 M;
  {
    float cy = cos(uTilt.x), sy = sin(uTilt.x), cx = cos(uTilt.y), sx = sin(uTilt.y);
    M = mat3(cy, 0., -sy, 0., 1., 0., sy, 0., cy) * mat3(1., 0., 0., 0., cx, sx, 0., -sx, cx);
  }
  // 물체를 돌리는 대신 카메라와 조명을 반대로 돌린다
  vec3 ro = vec3(0., 0., 4.2) * M;
  vec3 rd = normalize(vec3(uv, -3.5)) * M;
  float rr = length(uv);

  vec3 col = vec3(.0011, .0014, .0019);
  col += uArc * pw * (.034 * exp(-rr * rr * .8) + .006 * exp(-rr * .8));
  float glow = 0., core = 0.;

  float b = dot(ro, rd), disc = b * b - dot(ro, ro) + 1.52;
  if (disc > 0.) {
    float t = -b - sqrt(disc), tEnd = -b + sqrt(disc), d = 0.;
    bool hit = false;
    vec3 p;
    for (int i = 0; i < 84; i++) {
      p = ro + rd * t;
      d = scene(p);
      float pr = length(p.xy);
      float tube = length(vec2(pr - .70, p.z)) - .066;
      glow += exp(-max(tube, 0.) * 13.) * mix(.10, 1., gapMask(atan(p.y, p.x))) * chase(atan(p.y, p.x)) * min(d, .08);
      core += exp(-max(length(p) - .20, 0.) * 7.5) * min(d, .08);
      if (d < .0009) { hit = true; break; }
      t += d * .86;
      if (t > tEnd) break;
    }
    if (hit) {
      float id = matId;
      vec3 n = normalAt(p);
      float r = length(p.xy), a = atan(p.y, p.x);
      vec3 er = vec3(p.xy / max(r, 1e-3), 0.), et = vec3(-er.y, er.x, 0.);
      if (id == 4.) {
        float f = max(dot(n, -rd), 0.);
        float w = chase(a);
        col = mix(uArc * 1.3, mix(uArc, vec3(1.), .25 + .62 * smoothstep(.3, 1.2, w)) * 3.6, smoothstep(.2, .95, f)) * pw * (.18 + w);
      } else if (id == 5.) {
        float f = max(dot(n, -rd), 0.);
        vec3 hot = mix(uArc, vec3(1.), .90);
        float e = smoothstep(.262, .0, r);
        col = mix(uArc * .42, hot * 3.6, pow(e, 1.55));
        float iris = abs(sin((a - uSpin * .5) * 30.)) * smoothstep(.115, .15, r) * smoothstep(.232, .205, r);
        col *= 1. - .42 * iris;
        col += hot * .9 * (smoothstep(.0045, .0, abs(r - .118)) + .8 * smoothstep(.004, .0, abs(r - .238)));
        col *= .72 + .28 * f;
        col *= pw;
        col += studio(M * reflect(rd, n), .02) * .16;
      } else {
        vec3 F0 = vec3(.36, .38, .41);
        float rough = .30;
        if (id == 1.) { n = normalize(n + er * (hash(floor(r * 620.)) - .5) * .085); rough = .26; }
        if (id == 2.) { F0 = vec3(.20, .215, .24); rough = .22; }
        if (id == 3.) { F0 = vec3(.86, .43, .24); rough = .20; }
        if (id == 6.) { F0 = vec3(.16, .18, .20); rough = .28; }
        if (id == 7.) { F0 = vec3(.07, .08, .09); n = normalize(n + et * (hash(floor((a + 4.) * 210.)) - .5) * .10); rough = .42; }
        if (id == 8.) { F0 = vec3(.83, .66, .43); n = normalize(n + et * (hash(floor(r * 480.)) - .5) * .05); rough = .24; }
        float nv = max(dot(n, -rd), 0.);
        vec3 F = F0 + (1. - F0) * pow(1. - nv, 5.) * .75;
        vec3 rf = reflect(rd, n);
        float ao = clamp(.28 + scene(p + n * .05) * 9. + scene(p + n * .12) * 3., 0., 1.);
        vec3 c = studio(M * rf, rough) * F * ao;

        // 빛나는 관과 코어가 주변 금속에 떨구는 빛
        vec3 L = er * .70 - p;
        float L2 = dot(L, L);
        vec3 ln = L / sqrt(L2 + 1e-4);
        float open = id == 3. || id == 2. ? smoothstep(.13, .215, abs(rep(a + TAU / 20., 10.))) : mix(.30, 1., gapMask(a));
        float spec = pow(max(dot(rf, ln), 0.), 14.) * 2.2 + max(dot(n, ln), 0.) * .55;
        c += uArc * F * spec * open * pw * chase(a) * .070 / (L2 + .022) * ao;
        vec3 K = vec3(0., 0., .06) - p;
        float K2 = dot(K, K);
        vec3 kn = K / sqrt(K2);
        c += mix(uArc, vec3(1.), .25) * F * (max(dot(n, kn), 0.) * .7 + pow(max(dot(rf, kn), 0.), 18.) * 2.5) * pw * .085 / (K2 + .05) * ao;

        // 가는 빛줄기: 안쪽 고리의 홈, 회전자 눈금
        if (id == 1. && abs(r - .485) < .0075 && p.z > .07) c += mix(uArc, vec3(1.), .35) * 1.9 * pw;
        if (id == 1. && abs(r - 1.02) < .0095 && p.z > .12) c += uArc * .55 * pw * chase(a) * chase(a);
        if (id == 6. && n.z > .5) {
          float tick = step(.62, fract((a + uSpin) * 22.));
          c += mix(uArc, vec3(1.), .30) * tick * step(abs(r - .395), .019) * 1.25 * pw;
        }
        col = c;
      }
    }
    // 얇은 유리 덮개의 반사
    float tg = (.20 - ro.z) / rd.z;
    vec3 g = ro + rd * tg;
    float gr = length(g.xy);
    if (gr < .905) {
      vec3 gn = normalize(vec3(g.xy * .30, 1.));
      col += studio(M * reflect(rd, gn), .05) * (.022 + .25 * pow(1. - abs(dot(gn, rd)), 5.));
    }
  }
  col += uArc * glow * 1.7 * pw;
  col += mix(uArc, vec3(1.), .22) * core * .75 * pw;

  // 끝나는 순간 퍼지는 파동
  if (uBurst > 0. && uBurst < 1.) {
    float w = uBurst * 2.6 + .25;
    col += mix(uArc, vec3(1.), .3) * exp(-abs(rr - w) * mix(46., 12., uBurst)) * pow(1. - uBurst, 2.) * .9;
  }

  // ACES 톤 매핑, 미세한 입자로 어두운 곳의 띠를 없앤다
  col *= uDim;
  col = clamp((col * (2.51 * col + .03)) / (col * (2.43 * col + .59) + .14), 0., 1.);
  col = pow(col, vec3(1. / 2.2));
  // 안쪽 화면에서는 하얗게 타는 정점만 누른다. 그 위에 놓인 작은 글자가 읽혀야 한다
  if (uDim < 1.) col = mix(col, .55 + .28 * (1. - exp((.55 - col) / .28)), step(.55, col));
  col += (hash2(gl_FragCoord.xy + fract(uTime) * 61.) - .5) * .012;
  gl_FragColor = vec4(col, 1.);
}`;
