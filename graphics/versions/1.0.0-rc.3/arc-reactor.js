/*!
MIT License

Copyright (c) 2027 Wayne Ryu (021flow)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
Third-party rights in Tribute are excluded. See https://github.com/021flow/arcreactor-core/blob/main/NOTICE.md
*/
// 원자로 셰이더: 거리 함수(SDF)로 만든 입체를 빛과 반사까지 계산해 그린다.
const FRAG = `
precision highp float;
uniform vec2 uRes, uCenter, uTilt;
uniform sampler2D uLetters;
const vec3 caseCenter = vec3(0.,-.21,0.);
const vec3 caseHalf = vec3(1.68,1.75,1.28);
uniform float uRadius, uTime, uSpin, uFlow, uPower, uBurst, uDim;
uniform vec3 uArc;
uniform float uStand, uUsage, uDetail, uClear;
uniform vec4 uCase; // glass, edges, bezel, lettering
uniform vec2 uMount; // post or support arms, base
uniform vec3 uLight, uFxA, uFxB, uFxC, uFxD;
uniform vec3 uDesign; // winding count, aperture sides, winding half-width
#define TAU 6.2831853
float matId;

float box2(vec2 p, vec2 b, float r){ vec2 q = abs(p) - b + r; return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r; }
float hash(float n){ return fract(sin(n * 127.1) * 43758.5453); }
float hash2(vec2 p){ return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453); }
float rep(float a, float n){ float s = TAU / n; return a - s * floor(a / s + .5); }
mat2 rot(float a){ float c = cos(a), s = sin(a); return mat2(c, -s, s, c); }
void add(inout float d, float v, float id){ if (v < d) { d = v; matId = id; } }

float winding(float a){ return abs(rep(a + (uStand < 0. ? 0. : TAU / (2. * uDesign.x)), uDesign.x)); }
float aperture(float r, float a){
  if (uDesign.y < 3.) return r;
  return r * cos(rep(a - TAU * .25 + TAU / (2. * uDesign.y), uDesign.y));
}
float scene(vec3 p){
  float r = length(p.xy), a = atan(p.y, p.x), z = p.z, d = 1e3;
  matId = 0.;

  // A stepped circular plinth with a light strip, twin forks and pivot caps.
  if (uStand > .5) {
    if (uMount.y > .5) {
      float base = length(p.xz);
      add(d, box2(vec2(base, p.y + 1.68), vec2(.99,.076),.032), 2.);
      add(d, box2(vec2(base, p.y + 1.595), vec2(.945,.014),.009), 9.);
      add(d, box2(vec2(base, p.y + 1.525), vec2(.94,.058),.026), 1.);
      add(d, box2(vec2(base, p.y + 1.465), vec2(.72,.034),.018), 7.);
    }
    if (uMount.x > .5) {
      vec3 arm = vec3(abs(p.x), p.y, z);
      arm.x -= .63 + .44 * (p.y + 1.45);
      add(d, .88 * max(box2(arm.xz, vec2(.094,.119),.023), abs(p.y + 1.005) - .49), 2.);
      add(d, .88 * max(box2(arm.xz - vec2(0.,.118),vec2(.018,.007),.004),abs(p.y + 1.09)-.295), 9.);
      vec2 pivot = vec2(abs(p.x) - .985, p.y + .604);
      add(d, box2(vec2(length(pivot),z),vec2(.161,.201),.016),1.);
      add(d, box2(vec2(length(pivot),z-.205),vec2(.102,.022),.01),8.);
      add(d, length(vec2(length(pivot)-.071,z-.226))-.009,9.);
    }
  }
  if (uStand < 0.) {
    // A machined bezel, inner lip, rear housing, and tubular mounting post.
    if (uCase.z > .5) {
      add(d, box2(vec2(r-1.105,z),vec2(.145,.134),.023),10.);
      // Polished turned lips with a recessed shadow line.
      add(d, length(vec2(r-1.236,z-.128))-.010,11.);
      add(d, length(vec2(r-.979,z-.134))-.009,11.);
    }
    add(d, box2(vec2(r-.96,z-.09),vec2(.016,.058),.009),11.);
    add(d, box2(vec2(r,z+.155),vec2(uCase.z > .5 ? 1.115 : .965,.10),.042),2.);
    if (uMount.x > .5) {
      add(d, box2(vec2(length(p.xz),p.y+1.46+.13*uCase.z),vec2(.245,.53-.13*uCase.z),.018),11.);
      float shaft = length(p.xz);
      add(d, box2(vec2(shaft,p.y+1.935),vec2(.325,.044),.013),2.);
      add(d, box2(vec2(shaft,p.y+1.87),vec2(.278,.026),.009),11.);
      add(d, length(vec2(shaft-.244,p.y+1.829))-.009,2.);
      add(d, length(vec2(shaft-.244,p.y+1.27))-.013,11.);
    }
    if (uMount.y > .5) {
      float base = box2(p.xz,vec2(1.74,1.34),.025);
      add(d, box2(vec2(base+1.5,p.y+2.036),vec2(1.5,.086),.012),12.);
      add(d, max(base+.016,abs(p.y+2.117)-.012),11.);
      add(d, max(base+.055,abs(p.y+2.14)-.029),7.);
    }
  } else if (uCase.z > .5) {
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
  float ca = rep(a, uDesign.x);
  vec3 cq = abs(vec3(r - 1.035, ca * r, z)) - vec3(.128, .042, .168);
  float cl = length(max(cq + .016, 0.)) - .016;
  cl = max(cl, -(length(vec2(r - 1.035, ca * r)) - .014 + max(0., .12 - z)));
  add(d, cl, 8.);
  }
  // 바닥판
  add(d, max(abs(z + .19) - .02, r - .98), 7.);
  // 빛나는 관
  add(d, length(vec2(r - .70, z)) - .066, 4.);
  // 구리 코일: 감긴 선의 골까지
  float al = winding(a);
  vec2 q = vec2(r - .70, z);
  float wire = abs(sin(al * 82.));
  float co = box2(q, vec2(.122, .112), .05) + .007 - .010 * wire;
  co = max(co, (al - uDesign.z) * r);
  add(d, co * .8, 3.);
  float fl = max(box2(q, vec2(.146, .136), .036), (abs(al - uDesign.z - .012) - .0125) * r - .002);
  fl = max(fl, -box2(q, vec2(.10, .09), .03));
  add(d, fl, 2.);
  // Terminal fasteners sit proud of the winding end plates.
  if (al < uDesign.z+.07 && z>.075) {
    vec2 lug=vec2(abs(r-.70)-.102,(al-uDesign.z-.010)*r);
    float bolt=box2(vec2(length(lug),z-.137),vec2(.021,.010),.005);
    add(d,max(bolt,-max(length(lug)-.009,.142-z)),8.);
  }
  if (uStand < 0.) {
    // Three retaining arms over a stack of luminous circular louvers.
    add(d, box2(vec2(r,z+.034),vec2(.55,.064),.012),7.);
    add(d, box2(vec2(r-.513,z-.067),vec2(.032,.039),.009),2.);
    float spoke = abs(rep(a - 1.26, 3.));
    add(d, max(box2(vec2(r-.344,z-.111),vec2(.159,.024),.008),spoke*r-.045),2.);
    float slot = abs(mod(r-.193,.054)-.027);
    add(d, max(max(slot-.014,abs(z-.072)-.009),abs(r-.315)-.125),9.);
    add(d, max(abs(r-.477)-.015,max(abs(z-.063)-.012,abs(rep(a,36.))-.044)),9.);
    add(d, (length(p*vec3(1.,1.,1.6))-.188)/1.6,5.);
    return d;
  }
  // 안쪽 고리 두 개와 받침살
  float ir = box2(vec2(r - .485, z), vec2(.036, .115), .010);
  ir = max(ir, -box2(vec2(r - .485, z - .115), vec2(.007, .02), .002));
  add(d, ir, 1.);
  // Polygonal lenses and machined bezels share the same cross section.
  if (uDesign.y >= 3.) {
    float edge = aperture(r, a);
    float size = .416 * cos(TAU / (2. * uDesign.y));
    add(d, box2(vec2(edge - size, z - .02), vec2(.019,.112), .007), 8.);
    add(d, box2(vec2(edge - size + .042, z - .015), vec2(.021,.084), .012), 2.);
    add(d, max(edge - size + .066, abs(z) - .086 + .22 * r * r), 5.);
    float spoke = rep(a - TAU * .25, uDesign.y);
    add(d, max(box2(vec2(r - .39, abs(spoke) * r), vec2(.08,.018), .005),abs(z + .07) - .03), 6.);
    return d;
  }
  if (uDesign.y == 1.) {
    add(d, length(vec2(r - .325, z - .055)) - .055, 4.);
    add(d, box2(vec2(r - .23, z), vec2(.029,.10), .012), 8.);
    add(d, max(r - .20, abs(z) - .07), 7.);
    return d;
  }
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
  float w = .018 + rough * .44;
  vec2 q = rot(-.22)*(d.xy-uLight.xy);
  float key = (1.-smoothstep(-w,w,box2(q,vec2(.34,.25),.044)))*smoothstep(-.1,.45,d.z);
  float strip = 1.-smoothstep(.026,.046+w,abs(d.x-.68+d.y*.21));
  float bounce = 1.-smoothstep(.01,.06+w,abs(d.y+.71-.16*d.x));
  float skylight = smoothstep(.35,.97,d.y);
  vec3 env = mix(vec3(.022,.016,.013),vec3(.10,.14,.18),skylight);
  env += vec3(.075,.096,.125)*smoothstep(-.32,.32,d.y);
  env += vec3(1.,.94,.84)*key*uLight.z*1.8;
  env += vec3(.62,.82,1.)*strip*1.9*smoothstep(-.26,.3,d.z);
  env += vec3(1.,.65,.39)*bounce*.57;
  return env;
}

// GGX distribution with a finite light size, Smith visibility and Schlick Fresnel.
vec3 metalLight(vec3 n,vec3 v,vec3 l,vec3 f0,float rough){
  vec3 h = normalize(v+l);
  float nl = max(0.,dot(n,l)), nv = max(.001,dot(n,v));
  float nh = max(dot(n,h),0.);
  float a2 = rough*rough*rough*rough+.016;
  float d = nh*nh*(a2-1.)+1.;
  float vis = .5/max(.001,nl*sqrt(nv*nv*(1.-a2)+a2)+nv*sqrt(nl*nl*(1.-a2)+a2));
  vec3 fresnel = f0+(1.-f0)*pow(clamp(1.-dot(v,h),0.,1.),5.);
  return fresnel * (nl*vis*a2/(3.14159*d*d)) * vec3(1.,.95,.87)*uLight.z;
}

// Broad reflection bands follow the lathe direction instead of the screen.
float turned(vec3 p,float radius){
  float band = sin(radius*642.+.4*sin(radius*76.));
  float brush = hash(floor(radius*570.))-.5;
  float fade = smoothstep(70.,340.,uRadius);
  return (.045*band+.14*brush)*fade + .032*(hash2(floor(p.xy*255.))-.5);
}
float contact(vec3 p,vec3 n,vec3 l){
  float nearD=scene(p+n*.033);
  float farD=scene(p+n*.123);
  float occ=clamp(.25+nearD*12.+farD*3.,.18,1.);
  if(uDetail>.5 && dot(n,l)>.05){
    vec3 start=p+n*.009;
    float penumbra=clamp(min(scene(start+l*.054)*33.,scene(start+l*.164)*12.),0.,1.);
    occ *= .47+.53*penumbra;
  }
  return occ;
}

// 관을 따라 도는 두 갈래의 밝은 물결
float chase(float a){ float c = .5 + .5 * cos(2. * a + uFlow); return .26 + 1.25 * c * c * c; }
float gapMask(float a){ return smoothstep(uDesign.z + .009, uDesign.z + .08, winding(a)); }

// Intersect both surfaces of the glass volume. The nearest opaque hit
// suppresses rear edges and reflections behind the mechanism and plinth.
vec2 glassInterval(vec3 ro, vec3 rd, vec3 halfSize){
  vec3 inv = 1. / (sign(rd)*max(abs(rd),vec3(.00001))+vec3(.0000001));
  vec3 a = (-halfSize-ro)*inv, b = (halfSize-ro)*inv;
  vec3 lo = min(a,b), hi = max(a,b);
  return vec2(max(max(lo.x,lo.y),lo.z), min(min(hi.x,hi.y),hi.z));
}
vec3 glassPane(vec3 color,vec3 point,vec3 ray,mat3 M,float back){
  vec3 gap = caseHalf-abs(point);
  vec3 normal = gap.x < min(gap.y,gap.z) ? vec3(sign(point.x),0.,0.) :
    (gap.y < gap.z ? vec3(0.,sign(point.y),0.) : vec3(0.,0.,sign(point.z)));
  float edge = max(0.,max(min(gap.x,gap.y),min(max(gap.x,gap.y),gap.z)));
  float facing = abs(dot(ray,normal));
  float fresnel = .041+.77*pow(1.-facing,5.);
  float bevel = .017/max(.44,facing);
  float internal = 1.-smoothstep(.001,.008,abs(edge-bevel));
  vec3 reflection = M*reflect(ray,normal);
  float stripe = abs(reflection.x+.22*reflection.y+uLight.x*.75);
  float soft = .35*(1.-smoothstep(.01,.22,stripe));
  float seam = 1.-smoothstep(bevel-.005,bevel+.008,edge);
  float glint = 1.-smoothstep(.001,.008,abs(edge-.008));
  // The reflection of a tall diffuser drifts across the front and side panels.
  vec2 windowUV = rot(.13)*(reflection.xy + vec2(.24*uLight.x,.035*uLight.y) + (M*point).xy*.105);
  float windowBand=1.-smoothstep(.002,.095,abs(windowUV.x+.22));
  float mullion=smoothstep(.001,.006,abs(windowUV.x+.245));
  float panel=windowBand*mullion*(1.-smoothstep(.18,.4,abs(windowUV.y-.13)));
  vec3 light = studio(reflection,.18)*.29 + vec3(.054,.092,.11)+soft*uLight.z;
  light+=vec3(.62,.79,.93)*panel*uLight.z*1.60;
  float strength = mix(1.,.37,back);
  vec3 original = color;
  color *= exp(-vec3(.046,.013,.019)*strength/max(.18,facing));
  color *= 1.-strength*fresnel*.52;
  color += light * fresnel * strength;
  vec3 rim = vec3(.003,.041,.033) + vec3(.12,.34,.29)*glint + light*.061;
  rim += vec3(.14,.45,.34)*internal + vec3(.006,.035,.027)*smoothstep(0.,bevel,edge);
  rim += .14*studio(M*reflect(ray,normalize(normal+.24*normalize(point))),.09);
  float streak = abs(point.x-.24*point.y+1.25);
  color += vec3(.52,.82,1.) * .013 * (1.-smoothstep(.01,.18,streak)) * strength;
  float seamFade=.5+.5*smoothstep(-1.5,1.5,point.y);
  rim*=seamFade;
  return mix(mix(original,color,uCase.x),rim,strength*seam*.82*uCase.y);
}

void main(){
  vec2 uv = (gl_FragCoord.xy - uCenter) / uRadius;
  float breath = 1. + .035 * sin(uTime * 1.5) + .012 * sin(uTime * 11.);
  float pw = uPower * breath;
  mat3 M;
  {
    float cy = cos(uTilt.x), sy = sin(uTilt.x), cx = cos(uTilt.y), sx = sin(uTilt.y);
    mat3 yaw = mat3(cy, 0., -sy, 0., 1., 0., sy, 0., cy);
    mat3 pitch = mat3(1., 0., 0., 0., cx, sx, 0., -sx, cx);
    M = uStand < 0. ? pitch*yaw : yaw*pitch;
  }
  // 물체를 돌리는 대신 카메라와 조명을 반대로 돌린다
  bool tribute = uStand < 0.;
  vec3 ro = vec3(0., 0., tribute ? 10. : 4.2) * M;
  if (tribute && uCase.x+uCase.y+uMount.x+uMount.y > .5) ro.y -= .30;
  vec3 rd = normalize(vec3(uv, tribute ? -10. : -3.5)) * M;
  float opaque = 100.;
  float surface = 0.;
  float rr = length(uv);

  vec3 col = vec3(.0011, .0014, .0019);
  // Seamless, vignetted studio sweep behind the display case.
  if (uClear<.5 && uStand!=0. && uMount.y>.5) {
    float floorY=tribute ? -2.169 : -1.756;
    vec3 point=ro+rd*((floorY-ro.y)/min(-.0001,rd.y));
    vec2 size=tribute?vec2(1.70,1.28):vec2(.96);
    float dist=tribute?box2(point.xz,size,.06):length(point.xz)-.96;
    float floorMask=smoothstep(.0,.045,-rd.y)*exp(-.085*dot(point.xz,point.xz));
    float shadow=1.-.94*exp(-3.1*max(0.,dist));
    col+=vec3(.023,.028,.032)*floorMask*shadow;
    col+=vec3(.004,.006,.009)*exp(-.30*dot(uv,uv));
  }
  col += uArc * pw * (.034 * exp(-rr * rr * .8) + .006 * exp(-rr * .8));
  float glow = 0., core = 0.;

  float b = dot(ro, rd), disc = b * b - dot(ro, ro) + (tribute ? 9.8 : mix(1.52, 4.25, uStand));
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
      if (uDesign.y != 1.) core += exp(-max(length(p) - .20, 0.) * 7.5) * min(d, .08);
      if (d < .0009) { hit = true; break; }
      t += d * .86;
      if (t > tEnd) break;
    }
    if (hit) {
      float id = matId;
      opaque = t;
      surface = id;
      vec3 n = normalAt(p);
      float r = length(p.xy), a = atan(p.y, p.x);
      vec3 er = vec3(p.xy / max(r, 1e-3), 0.), et = vec3(-er.y, er.x, 0.);
      vec3 dir = normalize(vec3(uLight.xy,1.)) * M;
      if (id == 10. || id == 11. || id == 12.) {
        bool post = id==11. && p.y < -1.03 && abs(p.x)<.32;
        float grain=turned(p,post?p.y:id==12.?p.z:r);
        vec3 tangent=post?vec3(0.,1.,0.):er;
        vec3 brushed=normalize(n+tangent*grain*.30);
        vec3 rf=M*reflect(rd,brushed);
        float key=max(dot(n,dir),0.)*uLight.z;
        float sheen=pow(abs(dot(normalize(dir-rd),er)),6.);
        vec3 steel=vec3(.25,.277,.283)*(.30+.50*key+grain);
        steel+=studio(rf,.38)*.104+metalLight(brushed,-rd,dir,vec3(.52),.53)*.17;
        steel*=.86+.16*p.y+.13*p.x+.12*sheen;
        steel+=.032*uArc*pw*exp(-abs(r-.95)*10.);
        if (id==10.) {
          vec2 axis=length(uLight.xy)>.001?normalize(uLight.xy):vec2(.6,.8);
          float tilt=dot(axis,er.xy);
          float lobe=pow(abs(tilt),9.);
          float hotEdge=pow(abs(dot(axis,et.xy)),20.);
          float polish=sin(840.*r+1.1*sin(31.*r))*smoothstep(95.,235.,uRadius);
          steel*=.59+.19*p.y+.15*tilt+.12*grain+.042*polish;
          steel+=uLight.z*(vec3(.23,.266,.30)*lobe+vec3(.18,.14,.11)*hotEdge);
          steel+=vec3(.012,.015,.019)*sin(8.*a+.77);
          vec2 st=vec2(p.x,-p.y)/2.50+.5;
          float ink=uCase.w*texture2D(uLetters,st).a;
          float relief=uCase.w*texture2D(uLetters,st+vec2(.0006,-.0011)).a;
          steel=max(steel,vec3(.079,.091,.096))+max(0.,relief-ink)*.19;
          steel*=1.-.53*exp(-abs(r-.989)*205.);
          col=mix(steel,vec3(.004,.005,.006)+steel*.018,ink*smoothstep(.64,.98,n.z));
        } else if(id==11.) {
          float occlusion=post?.52+.46*smoothstep(.0,.28,-p.y-1.21):1.;
          col=(steel*.48+studio(rf,.19)*.48+uArc*pw*.022)*occlusion;
          if(post){
            float azimuth=dot(n,vec3(1.,0.,0.)*M);
            float flag=smoothstep(-.6,-.42,azimuth)*(1.-smoothstep(-.15,.06,azimuth));
            col*=1.-.74*flag;
            col+=vec3(.23,.26,.28)*exp(-10.*abs(azimuth+.72))*uLight.z;
            col*=.68+.32*smoothstep(.0,.16,p.y+1.88);
          }
        } else {
          float radius=length(p.xz);
          vec2 offset=p.xz+dir.xz*.50;
          float shadow=1.-uMount.x*.88*exp(-6.*max(0.,radius-.29));
          shadow*=1.-.62*exp(-1.3*dot(offset,offset));
          float top=max(n.y,0.);
          vec3 plinth=steel*.41+studio(rf,.39)*.105;
          plinth*=.63+.34*smoothstep(-1.5,1.6,p.x-.33*p.z);
          vec2 edgeDist=abs(abs(p.xz)-vec2(1.66,1.26));
          float perimeter=min(edgeDist.x,edgeDist.y);
          plinth*=1.-.58*exp(-85.*perimeter);
          plinth+=.076*exp(-135.*abs(perimeter-.019))*top;
          float edgeLight=exp(-68.*abs(p.y+2.075));
          plinth+=vec3(.12,.14,.16)*edgeLight;
          // Blurred virtual image of the post and the luminous rim in brushed steel.
          vec3 mirror=reflect(rd,n);
          vec3 reflected=p+mirror*max(0.,-p.z/max(.01,-mirror.z));
          float footprint=exp(-3.*abs(reflected.x));
          vec3 ghost=vec3(.05,.07,.08)*footprint;
          float reflectedRing=exp(-4.*abs(length(reflected.xy)-1.10));
          ghost+=vec3(.08,.086,.10)*reflectedRing;
          ghost+=uArc*pw*.14*exp(-6.*abs(length(reflected.xy)-.69));
          col=plinth*(.39+.68*top)*shadow+ghost*top*smoothstep(.02,.3,p.z);
        }
      } else if (id == 9.) {
        float tubeEdge=abs(sin((r-.193)*58.1776));
        col=mix(uArc,vec3(1.),.29+.39*tubeEdge)*pw*(1.08+1.74*tubeEdge);
      } else if (id == 4.) {
        float f = clamp(dot(n, -rd), 0.,1.);
        float w = chase(a);
        float inner = pow(f,3.);
        float occlusion=.44+.56*gapMask(a);
        vec3 plasma=mix(uArc*.79,mix(uArc,vec3(1.),.47)*3.1,inner);
        col=plasma*pw*(.39+w*.89)*occlusion;
        col+=mix(uArc,vec3(1.),.55)*.48*exp(-200.*abs(r-.724))*pw;
      } else if (id == 5.) {
        float f = clamp(dot(n, -rd), 0.,1.);
        vec3 hot = mix(uArc, vec3(1.), .90);
        float lens = r;
        if (uDesign.y >= 3.) lens = .262 * aperture(r,a) / (.416 * cos(TAU / (2. * uDesign.y)) - .066);
        if(tribute) lens*=1.3936;
        float e = 1. - smoothstep(0., .262, lens);
        col = mix(uArc * .42, hot * 3.6, pow(e, 1.55));
        float iris = abs(sin((a - uSpin * .5) * 30.)) * smoothstep(.115, .15, r) * (1.-smoothstep(.205,.232,r));
        col *= 1. - .42 * iris;
        col += hot * .9 * ((1.-smoothstep(.0,.0045,abs(r-.118))) + .8 * (1.-smoothstep(.0,.004,abs(lens-.238))));
        float grooves=sin(lens*465.+.22*sin(a*4.));
        col *= (.68+.32*f)*(.96+.04*grooves);
        col += uArc*.63*exp(-180.*abs(lens-.221));
        col *= pw;
        col += studio(M * reflect(rd, n), .02) * .16;
      } else {
        vec3 F0 = vec3(.36, .38, .41);
        float rough = .30;
        if (id == 1.) { n = normalize(n + er * (hash(floor(r * 620.)) - .5) * .085); rough = .26; }
        if (id == 2.) { F0 = vec3(.20, .215, .24); rough = .22; }
        if (id == 3.) { F0 = uDesign.y == 0. ? vec3(.86, .43, .24) : mix(vec3(.39,.43,.49), uArc, .32); rough = .20; }
        if (id == 6.) { F0 = vec3(.16, .18, .20); rough = .28; }
        if (id == 7.) { F0 = vec3(.07, .08, .09); n = normalize(n + et * (hash(floor((a + 4.) * 210.)) - .5) * .10); rough = .42; }
        if (id == 8.) { F0 = vec3(.83, .66, .43); n = normalize(n + et * (hash(floor(r * 480.)) - .5) * .05); rough = .24; }
        float brush=turned(p,r);
        if(id==1. || id==8.) n=normalize(n+er*brush*.48);
        float nv = clamp(dot(n, -rd), 0.,1.);
        vec3 F = F0 + (1. - F0) * pow(1. - nv, 5.) * .75;
        vec3 rf = reflect(rd, n);
        float ao = contact(p,n,dir);
        vec3 c = studio(M * rf, rough) * F * ao*.76;
        c+=metalLight(n,-rd,dir,F0,rough)*ao*.24;
        if(id==3.) {
          // Lacquer over separate copper turns with dark oxide in the valleys.
          float turns=abs(sin(winding(a)*82.));
          float ridge=smoothstep(.04,.84,turns);
          float strand=hash(floor(winding(a)*82./3.14159));
          vec3 wireColor=uDesign.y==0.?vec3(.79,.213,.059):F0;
          float ribbon=pow(max(0.,1.-abs(dot(er,normalize(dir-rd)))),3.);
          c*=mix(vec3(.26,.16,.11),vec3(.98,.83,.69),ridge);
          c*=.74+.26*smoothstep(.0,.096,abs(r-.7));
          c+=wireColor*(.083+.18*ribbon+.052*strand)*ridge*ao*(.36+.64*uLight.z);
          c+=vec3(.98,.82,.64)*pow(ridge,6.)*.10*max(dot(n,dir),0.)*uLight.z;
        } else if(id==1. || id==2. || id==8.) {
          float streak=abs(dot(er,normalize(dir-rd)));
          c+=F0*ao*(.047+.153*pow(1.-streak,7.))*(.92+brush)*uLight.z;
          if(id==1. && r>1.) c*=1.-.46*exp(-380.*abs(r-1.047));
        }

        // 빛나는 관과 코어가 주변 금속에 떨구는 빛
        vec3 L = er * .70 - p;
        float L2 = dot(L, L);
        vec3 ln = L / sqrt(L2 + 1e-4);
        float open = id == 3. || id == 2. ? smoothstep(uDesign.z - .066, uDesign.z + .019, winding(a)) : mix(.30, 1., gapMask(a));
        float spec = pow(max(dot(rf, ln), 0.), 14.) * 2.2 + max(dot(n, ln), 0.) * .55;
        c += uArc * F * spec * open * pw * chase(a) * .070 / (L2 + .022) * ao;
        vec3 K = vec3(0., 0., .06) - p;
        float K2 = dot(K, K);
        vec3 kn = K / sqrt(K2);
        c += mix(uArc, vec3(1.), .25) * F * (max(dot(n, kn), 0.) * .7 + pow(max(dot(rf, kn), 0.), 18.) * 2.5) * pw * .085 / (K2 + .05) * ao;

        // 가는 빛줄기: 안쪽 고리의 홈, 회전자 눈금
        if (id==7. && r>.54 && r<.93) {
          float cut=abs(rep(a,60.))*r;
          float slots=(1.-smoothstep(.012,.018,cut))*smoothstep(.83,.85,r);
          c*=1.-.86*slots;
          c+=uArc*pw*gapMask(a)*.06*exp(-36.*abs(r-.828));
        }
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
    if (gr < .905 && tg <= opaque) {
      vec3 gn = normalize(vec3(g.xy * .30, 1.));
      col += studio(M * reflect(rd, gn), .05) * (.022 + .25 * pow(1. - abs(dot(gn, rd)), 5.));
    }
  }
  col += uArc * glow * 1.35 * pw;
  col += mix(uArc, vec3(1.), .22) * core * .75 * pw;

  vec3 solid = col;
  // 끝나는 순간 퍼지는 파동
  if (uBurst > 0. && uBurst < 1.) {
    float w = uBurst * 2.6 + .25;
    col += mix(uArc, vec3(1.), .3) * exp(-abs(rr - w) * mix(46., 12., uBurst)) * pow(1. - uBurst, 2.) * .9;
  }

  // Animated light fields, evaluated before tone mapping.
  float angle = atan(uv.y, uv.x);
  vec2 face = (ro + rd * ((.16-ro.z) / min(rd.z,-.001))).xy;
  if (uStand < 0.) {
    rr = length(face)*.86;
    angle = atan(face.y, face.x);
  }
  if (uFxA.x > .5) {
    col *= .65 + .45 * sin(uTime * 1.85);
  }
  if (uFxA.y > .5) {
    float sweep = fract((angle - uTime * 1.65) / TAU);
    col += uArc * pw * pow(sweep, 9.) * (1. - smoothstep(.80,1.02,rr));
  }
  if (uFxA.z > .5) {
    float wave = fract(rr * 1.7 - uTime * .72);
    col += uArc * pw * exp(-wave * 18.) * (1. - smoothstep(.6,1.35,rr));
  }
  if (uFxB.x > .5) {
    for (int k = 0; k < 5; k++) {
      float seed = float(k) * 7.;
      float bend = .12 * sin(rr*25.+seed+uTime*7.) + .046*sin(rr*75.-uTime*13.+seed);
      float bolt = abs(rep(angle + seed + bend + .33*uTime, TAU));
      col += mix(uArc,vec3(1.),.3) * pw * exp(-bolt*rr*135.) *
        smoothstep(.21,.35,rr) * (1. - smoothstep(.65,.94,rr)) * (1.+sin(seed+uTime*4.));
    }
  }
  if (uFxB.y > .5) {
    float lane = floor(rr * 38.);
    float tail = fract(angle / TAU * 3. + hash(lane) + uTime * (.17 + hash(lane)));
    col += uArc * pw * pow(tail,22.) * exp(-abs(rr-.9)*6.) *
      exp(-abs(fract(rr*38.)-.5)*7.) * 4.;
  }

  // Intersect the camera ray with the front coil plane so arcs follow the view.
  if (uFxB.z > .5 && uPower > .1 && rr < 1.22) {
    vec2 q = face;
    float radius = length(q);
    float sector = TAU / uDesign.x;
    float local = rep(atan(q.y,q.x) + (tribute ? sector*.5 : 0.), uDesign.x);
    float halfGap = sector*.5 - uDesign.z + .045;
    float x = .5 + .5 * local / halfGap;
    if (x > 0. && x < 1. && radius > .46 && radius < .99) {
      float coil = floor(atan(q.y,q.x)/sector + (tribute ? 1. : .5) + uDesign.x);
      float clock = uTime*3.2 + hash(coil)*5.;
      float seed = coil*37. + floor(clock)*17.;
      float flash = step(.53,hash(seed)) * (1.-smoothstep(.32,.94,fract(clock)));
      float jitter = floor(uTime*14.) + seed;
      float teeth = x*9.;
      float noise = mix(hash(floor(teeth)+jitter),hash(floor(teeth)+1.+jitter),fract(teeth))-.5;
      float line = radius - .755 - sin(x*3.14159)*(.094 + noise*.105 + .011*sin(x*64.+jitter));
      float branch = abs(line - (x-.45)*.37 + .012*sin(66.*x+jitter));
      float dist = min(abs(line), branch + max(0.,abs(x-.555)-.105));
      float edge = min(x,1.-x)*halfGap;
      float spark = 4.5*exp(-dist*140.) + .22*exp(-dist*39.) + 2.*exp(-length(vec2(edge,line))*60.);
      col += mix(uArc,vec3(.56,.66,1.),.6)*spark*flash*pw;
    }
  }

  // Bound the added light when several layers occupy the same pixels.
  vec3 fx = vec3(0.);
  if (uFxC.x > .5) {
    float curtain = .82 + .10*sin(3.*angle+uTime) + .042*sin(7.*angle-1.7*uTime);
    float ray = .6 + .4*sin(65.*angle + 4.*sin(11.*angle+uTime));
    vec3 hue = mix(vec3(.018,.95,.63), vec3(.52,.13,1.), .5+.5*sin(angle*2.-uTime));
    fx += hue * ray * exp(-abs(rr-curtain)*12.) * .58;
  }
  if (uFxC.y > .5) {
    vec2 grid = uv * 8.;
    float seed = hash2(floor(grid));
    vec2 point = abs(fract(grid)-.5-.55*vec2(hash(seed*83.)-.5,seed-.5));
    float bright = pow(.5+.5*sin(uTime*(1.5+seed)+seed*432.),5.);
    float star = exp(-length(point)*30.) + exp(-min(point.x,point.y)*88.-max(point.x,point.y)*9.);
    fx += mix(uArc, vec3(1.),.76)*star*bright*step(.68,seed)*smoothstep(.3,.7,rr)*3.;
  }
  if (uFxC.z > .5) {
    float beam = exp(-abs(uv.y)*165.) + .14*exp(-abs(uv.y)*24.);
    float ghost = abs(length(uv - vec2(.58+.12*sin(uTime),0.))-.09);
    fx += mix(uArc,vec3(.55,.72,1.),.45) * (beam*exp(-abs(uv.x)*1.4)+.16*exp(-ghost*110.))
      * (1.+.48*sin(uTime*2.1));
  }
  if (uFxD.x > .5) {
    float braid = sin(5.*angle - 2.*uTime);
    vec2 strand = abs(vec2(rr-.53) + vec2(.073,-.073)*braid);
    fx += (uArc*exp(-strand.x*84.) + vec3(.62,.82,1.)*exp(-strand.y*95.)) * .91;
  }
  if (uFxD.y > .5) {
    float phase = angle*2. - uTime + rr*3.;
    vec3 spectrum = .5+.5*cos(phase+vec3(0.,2.094,4.189));
    fx += spectrum*spectrum * exp(-abs(rr-.7)*9.) * (.42+.25*cos(14.*angle+uTime));
  }
  if (uFxD.z > .5) {
    float turbulence = sin(angle*19.+uTime*2.)*.024 + cos(angle*41.-uTime*3.)*.014;
    float limb = rr-.965-turbulence;
    float streamer = pow(.5+.5*cos(angle*53.+3.*sin(angle*17.+uTime)),3.);
    fx += mix(uArc,vec3(1.,.52,.09),.69) *
      (1.2*exp(-abs(limb)*75.)+.5*streamer*exp(-abs(limb)*9.));
  }
  // Keep stacked emissive passes from washing out the machined parts.
  col += pw * fx / (1. + .92*fx);

  if (tribute) {
    if (surface >= 10. || surface == 7.) col = solid;
    vec3 origin = ro-caseCenter;
    vec2 pane = glassInterval(origin,rd,caseHalf);
    if (uCase.x + uCase.y > .5 && pane.x < pane.y && pane.x > 0.) {
      if (pane.y < opaque) col = glassPane(col,origin+pane.y*rd,rd,M,1.);
      if (pane.x < opaque) col = glassPane(col,origin+pane.x*rd,rd,M,0.);
    }
  }
  // ACES 톤 매핑, 미세한 입자로 어두운 곳의 띠를 없앤다
  col *= uDim;
  col = clamp((col * (2.51 * col + .03)) / (col * (2.43 * col + .59) + .14), 0., 1.);
  col = pow(col, vec3(1. / 2.2));
  // 안쪽 화면에서는 하얗게 타는 정점만 누른다. 그 위에 놓인 작은 글자가 읽혀야 한다
  if (uDim < 1.) col = mix(col, .55 + .28 * (1. - exp((.55 - col) / .28)), step(.55, col));
  col += (hash2(gl_FragCoord.xy + fract(uTime) * 61.) - .5) * .012;
  if (uUsage >= 0. && (!tribute || surface < 10.)) {
    // A 270 degree gauge leaves space for the mounting forks.
    vec2 gauge = uStand < 0. ? face : uv;
    float t = (atan(gauge.x, gauge.y) / TAU + .375) / .75;
    float band = 1. - smoothstep(.012,.019,abs(rr - (uStand < 0. ? .775 : 1.135)));
    if (t >= 0. && t < 1. && fract(t * 60.) < .84)
      col = mix(col, t < uUsage ? mix(uArc,vec3(1.),.26) : vec3(.135,.17,.22), band);
  }
  // Premultiplied emission over arbitrary host backgrounds.
  float alpha = opaque < 100. ? 1. : clamp(max(col.r,max(col.g,col.b)),0.,1.);
  if(uUsage>=0. && uClear>.5 && (!tribute || surface < 10.)){
    float gaugeAngle = atan((tribute ? face : uv).x, (tribute ? face : uv).y);
    float ring=abs(rr-(tribute?.775:1.135));
    if(abs(gaugeAngle)<2.3562) alpha=max(alpha,.91*(1.-smoothstep(.019,.029,ring)));
  }
  gl_FragColor = vec4(col, alpha);
}`;

// 빛의 색(0~1 RGB)과 회전 속도
const LOOK = {
  idle: { arc: [.18,.37,.58], css: '#799bbb', speed: .08 },
  thinking: { arc: [.55,.22,1], css: '#bd97ff', speed: .92 },
  streaming: { arc: [.03,.93,.95], css: '#47fafa', speed: 2.4 },
  warning: { arc: [1,.43,.02], css: '#ffb34d', speed: .75 },
  charging: { arc: [.54,1,.08], css: '#bcff57', speed: 1.2 },
  offline: { arc: [.15,.15,.16], css: '#707883', speed: 0 },
  default: { arc: [0.16, 0.62, 1.0], css: '#7fd0ff', speed: 0.5 },
  pending: { arc: [0.2, 0.74, 1.0], css: '#9adfff', speed: 1.6 },
  success: { arc: [0.1, 0.92, 0.58], css: '#6fe9ba', speed: 0.5 },
  error: { arc: [1.0, 0.17, 0.07], css: '#ff7a5e', speed: 0.2 },
};

const DESIGNS = {
  tribute: { geometry: [10,0,.19], arc: [.34,.85,1], css: '#aff3ff' },
  classic: { geometry: [10, 0, .196], ...LOOK.default },
  delta: { geometry: [6, 3, .27], arc: [.04, .95, .96], css: '#44f4f2' },
  hex: { geometry: [12, 6, .112], arc: [.56, .21, 1], css: '#b18aff' },
  halo: { geometry: [4, 1, .14], arc: [1, .49, .05], css: '#ffbd58' },
  nova: { geometry: [8, 4, .125], arc: [1, .12, .48], css: '#ff69ae' },
};

function getDesign(name) {
  if (!Object.hasOwn(DESIGNS, name)) throw new RangeError('Unknown reactor variant: ' + name);
  return DESIGNS[name];
}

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
  'uClear', 'uDetail', 'uDesign', 'uCase', 'uMount', 'uStand', 'uUsage', 'uLight', 'uFxA', 'uFxB', 'uFxC', 'uFxD',
];

export function reactorIcon(of = "default", variant = "classic") {
  const design = getDesign(variant);
  const [count, sides] = design.geometry;
  const color = checkState(of) === 'default' ? design.css : LOOK[of].css;
  const points = Array.from({ length: sides }, (_, i) => {
    const a = i * Math.PI * 2 / sides;
    return `${32 + 12 * Math.sin(a)},${32 - 12 * Math.cos(a)}`;
  });
  const lens = sides >= 3
    ? `<polygon points="${points.join(' ')}" fill="url(#g)" stroke="${color}"/>`
    : sides === 1
      ? `<circle cx="32" cy="32" r="10" fill="none" stroke="${color}" stroke-width="3"/>`
      : '<circle cx="32" cy="32" r="10" fill="url(#g)"/>';
  const coils = Array.from(
    { length: count },
    (_, i) =>
      `<rect x="29" y="7.5" width="6" height="11" rx="1.6" transform="rotate(${i * 360 / count} 32 32)" fill="url(#c)"/>`,
  ).join('');
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><defs><linearGradient id="m" x2="1" y2="1"><stop stop-color="#77828d"/><stop offset=".45" stop-color="#20262d"/><stop offset="1" stop-color="#59636e"/></linearGradient><linearGradient id="c" x2="1"><stop stop-color="#7d4022"/><stop offset=".5" stop-color="#f0b387"/><stop offset="1" stop-color="#7d4022"/></linearGradient><radialGradient id="g"><stop offset=".35" stop-color="#fff"/><stop offset="1" stop-color="${color}"/></radialGradient></defs><circle cx="32" cy="32" r="30" fill="#0a0d11" stroke="url(#m)" stroke-width="4"/><circle cx="32" cy="32" r="19" fill="none" stroke="${color}" stroke-width="5"/>${coils}${lens}</svg>`;
}


function centered(w, h) {
  return { x: w / 2, y: h / 2, r: Math.min(w, h) * 0.43, tilt: [0.24, 0.14], dim: 1 };
}

function checkState(value) {
  if (!Object.hasOwn(LOOK, value)) throw new RangeError('Unknown reactor state: ' + value);
  return value;
}

// Accept cumulative counts or a single model response. Never double-count subtotals.
export function tokenUsage(value, limit) {
  const usage = value?.usage ?? value;
  let used = typeof usage === 'number' ? usage : usage?.total_tokens;
  if (used === undefined) {
    const input = usage?.input_tokens ?? usage?.prompt_tokens;
    const output = usage?.output_tokens ?? usage?.completion_tokens;
    if (![input, output].every(n => Number.isSafeInteger(n) && n >= 0))
      throw new TypeError('Expected total_tokens or input and output token counts');
    used = input + output;
  }
  if (!Number.isSafeInteger(used) || used < 0 || !Number.isSafeInteger(limit) || limit <= 0)
    throw new RangeError('Expected non-negative tokens and a positive integer limit');
  return { used, limit, ratio: Math.min(1, used / limit) };
}

// Codex snapshots are cumulative. Claude Code streams multiple revisions per message.
export function readUsage(text, jsonl = false, lastTurn = false) {
  if (!jsonl) return tokenUsage(JSON.parse(text), 1).used;
  const seen = new Set();
  let total = 0;
  for (const line of text.split('\n').reverse()) {
    if (!line.includes('token_count') && !line.includes('usage')) continue;
    let row;
    try { row = JSON.parse(line); } catch { continue; }
    const payload = row?.payload;
    const snapshot = payload?.info?.[lastTurn ? "last_token_usage" : "total_token_usage"];
    if (payload?.type === 'token_count' && snapshot != null && !seen.size)
      return tokenUsage(snapshot, 1).used;
    const msg = row?.message;
    if (row?.type !== 'assistant' || !msg?.usage || typeof msg.id !== 'string' ||
        !msg.id || seen.has(msg.id)) continue;
    const {input_tokens, output_tokens, cache_creation_input_tokens = 0,
      cache_read_input_tokens = 0} = msg.usage;
    if (input_tokens == null || output_tokens == null) continue;
    for (const n of [input_tokens, output_tokens, cache_creation_input_tokens, cache_read_input_tokens])
      if (Number.isSafeInteger(n) && n >= 0) total += n;
      else throw new RangeError('Invalid Claude token count');
    seen.add(msg.id);
  }
  if (seen.size) return tokenUsage(total, 1).used;
  throw new RangeError('No complete usage snapshot');
}

const visualChecks = {
  variant: getDesign, state: checkState, view: v => vector(v, VIEW),
  light: v => vector(v, LIGHT), effect: effectFlags, 'hide-parts': visibleParts,
  quality: v => { if (!['auto','low','high'].includes(v)) throw new RangeError('Invalid quality'); },
  fps: v => { if (!['15','30','60'].includes(v)) throw new RangeError('Invalid fps'); },
  static: flag, stand: flag, transparent: flag
};
function flag(v) { if (v !== '') throw new RangeError('Invalid flag'); }

export function exportPreset(element) {
  const attributes = {};
  for (const key of Object.keys(visualChecks)) {
    if (element.hasAttribute(key))
      attributes[key] = ['static','stand','transparent'].includes(key) ? '' : element.getAttribute(key);
  }
  return {version:1, attributes};
}

export function applyPreset(element, preset) {
  const attrs = preset?.attributes;
  if (preset?.version !== 1 || !attrs || typeof attrs !== 'object' || Array.isArray(attrs))
    throw new TypeError('Invalid preset');
  for (const [key,value] of Object.entries(attrs)) {
    if (!Object.hasOwn(visualChecks,key) || typeof value !== 'string' ||
        value.length > 256 || /[^a-z0-9., +\-]/.test(value)) throw new TypeError('Invalid visual attribute');
    visualChecks[key](value);
  }
  for (const key of Object.keys(visualChecks)) {
    if (Object.hasOwn(attrs,key)) element.setAttribute(key,attrs[key]);
    else element.removeAttribute(key);
  }
}

function mounted(w, h) {
  const r = Math.min(w, h) * .286;
  return { x: w / 2, y: h / 2 - .28 * r, r, tilt: [.20,.16], dim: 1 };
}

export const effects = Object.freeze(['normal', 'breathe', 'scan', 'ripple', 'lightning', 'orbit', 'crackle',
  'aurora', 'starlight', 'flare', 'helix', 'prism', 'corona']);
export const states = Object.freeze(Object.keys(LOOK));
function effectFlags(value) {
  const names = Array.isArray(value) ? value : value.trim().split(/[ ,]+/);
  const flags = new Float32Array(effects.length - 1);
  for (const name of names) {
    if (!name || name === 'normal') continue;
    const index = effects.indexOf(name);
    if (index < 0) throw new RangeError('Unknown reactor effect: ' + name);
    flags[index - 1] = 1;
  }
  return flags;
}

function vector(value, bounds) {
  const numbers = typeof value === 'string' ? value.trim().split(/[ ,]+/).map(Number) : value;
  if (!Array.isArray(numbers) || numbers.length !== bounds.length ||
      !numbers.every((n,i) => Number.isFinite(n) && n >= bounds[i][0] && n <= bounds[i][1]))
    throw new RangeError('Invalid reactor view or lighting coordinates');
  return [...numbers];
}
export const parts = Object.freeze(['glass','edges','ring','engraving','post','base']);
function visibleParts(hidden) {
  const names = Array.isArray(hidden) ? hidden : hidden.split(/[ ,]+/).filter(Boolean);
  for (const name of names) {
    if (!parts.includes(name)) throw new RangeError('Unknown reactor part: ' + name);
  }
  return Float32Array.from(parts, name => names.includes(name) ? 0 : 1);
}
const VIEW = [[-55,55],[-40,40]];
const LIGHT = [[-1,1],[-1,1],[0,3]];
const studioLight = [-.42,.62,1.05];

// Outlines measured from the supplied reference. Coordinates are in tenths
// of a source pixel about the ring center. Even-odd filling preserves counters.
const engraving = 'M-1690 -335l-3 24 4 7 19 8 50 12 50 7 100 27 9 -5 8 -15 -1 -10 -9 -10 -46 -8 -34 -14 -4 -8 3 -40 -6 -26 -19 -32 -21 -9 -39 -5 -27 12 -14 14 -10 20zM-1649 -364l-1 21 13 13 47 11 9 -7 4 -14 -2 -18 -13 -23 -18 -6 -19 1 -12 9zM-1641 -527l-4 17 7 11 66 18 142 56 9 0 7 -5 6 -12 1 -17 -4 -6 -58 -21 -8 -4 -4 -9 23 -13 77 -25 18 -22 3 -10 -12 -11 -15 0 -64 24 -38 9 -5 -5 -7 -32 -18 -23 -20 -11 -29 -3 -21 6 -21 18 -13 18zM-1589 -565l-5 15 1 9 9 11 34 15 16 -5 6 -11 0 -18 -10 -19 -12 -5 -20 -2zM-1530 -767l0 21 8 25 12 27 14 15 48 30 18 6 40 5 22 -3 25 -9 22 -16 30 -30 14 -25 7 -32 2 -27 -12 -47 -26 -32 -56 -32 -28 -5 -52 7 -43 29 -37 52zM-1490 -782l-1 30 18 31 9 10 44 26 39 6 37 -11 25 -24 12 -27 -2 -37 -19 -40 -27 -22 -25 -8 -45 -2 -43 18 -11 19zM-1360 -1024l-2 33 22 56 41 39 50 18 47 -2 50 -28 29 -31 20 -41 0 -50 -17 -46 -12 -16 -22 -19 -25 -15 -21 -7 -60 0 -33 14 -23 18 -29 32zM-1320 -1036l-3 26 6 30 7 15 42 38 20 8 38 2 29 -10 29 -31 14 -23 -2 -32 -11 -31 -24 -26 -37 -21 -38 -2 -38 12 -19 20zM-1178 -1242l-8 12 8 22 28 22 51 50 65 75 5 4 7 -2 19 -10 5 -11 -4 -12 -56 -56 -3 -11 6 -11 32 -29 5 -12 -1 -7 -11 -8 -19 3 -27 23 -14 4 -19 -10 -14 -24 1 -8 8 -11 34 -24 2 -16 -6 -10 -7 -4 -17 1 -35 33zM-1161 1244l-5 15 16 11 11 -3 34 -27 18 -31 8 -5 18 -4 69 49 8 21 0 9 -22 21 -15 24 -25 27 7 12 11 7 6 0 10 -7 63 -77 22 -18 12 -27 35 -34 3 -16 -5 -6 -18 -1 -19 13 -13 24 -21 20 -17 3 -13 -6 -8 -11 -35 -27 -17 -30 13 -26 14 -14 20 -11 6 -9 -9 -27 -21 -6 -11 5 -6 16 -21 30 -21 20 -39 50zM-969 1405l-3 13 12 7 10 0 8 -2 57 -43 24 0 19 7 30 20 7 13 -18 79 11 10 22 11 4 -1 5 -4 7 -15 1 -30 23 -145 12 -35 -4 -13 -10 -8 -11 2 -19 20 -53 29 -26 23 -37 16zM-920 -1437l-4 17 6 11 8 3 9 -1 41 -20 18 5 18 22 15 33 59 94 16 3 13 -4 7 -6 4 -10 -5 -10 -76 -132 -7 -18 1 -9 6 -8 25 -14 11 -10 1 -9 -7 -15 -9 -5 -19 6 -59 42zM-829 1348l-3 12 5 10 17 5 14 -7 3 -18 -1 -9 -7 -6 -17 2zM-730 1524l1 20 21 26 58 12 22 -3 25 -9 27 -31 7 -37 -11 -29 -38 -42 -6 -21 0 -9 14 -16 12 -5 16 -1 19 10 15 24 7 -1 11 -7 8 -15 -7 -17 -17 -12 -26 -12 -37 -1 -32 15 -19 22 -6 35 5 18 13 24 27 24 6 24 -1 19 -20 20 -14 2 -20 -5 -40 -36zM-699 -1554l-8 14 2 10 35 87 31 65 5 28 6 11 28 4 14 -7 3 -8 -7 -28 -20 -45 -3 -17 2 -8 11 -7 46 -15 16 -10 13 1 15 14 29 72 16 3 17 -12 1 -17 -13 -37 -50 -138 -16 -25 -18 0 -21 20 2 17 26 52 -5 13 -19 11 -51 17 -17 2 -10 -10 -18 -52 -7 -10 -16 -3zM-420 -1445l-3 24 5 6 17 1 11 -11 15 -65 7 -12 8 -4 50 -10 10 1 11 7 37 56 12 3 14 -1 16 -11 -3 -10 -68 -101 -27 -36 -28 -51 -14 -11 -20 14 -35 166zM-388 1646l-2 5 4 10 16 7 9 -2 11 -11 41 -59 19 -4 40 4 13 5 8 11 10 60 6 16 13 8 20 1 8 -3 6 -14 -1 -10 -34 -122 -14 -78 -9 -20 -6 -4 -18 12 -32 48 -15 15 -9 19 -65 87zM-350 -1577l-7 17 2 9 6 7 18 -2 4 -5 0 -8 -10 -19 -4 -3zM-278 1547l-2 3 6 9 14 8 20 -8 -5 -28 -6 -5 -14 5zM-238 -1683l-9 13 2 9 6 5 49 1 15 6 8 29 16 149 3 5 11 6 17 -4 7 -7 2 -19 -12 -160 2 -8 11 -6 39 -3 7 -3 6 -11 -1 -7 -11 -12zM50 1475l10 163 6 51 4 7 11 6 18 0 6 -2 8 -11 1 -19 -6 -70 5 -11 77 -14 18 3 7 12 6 84 10 9 9 2 23 -7 7 -10 1 -7 -9 -51 -10 -100 0 -40 -5 -21 -7 -6 -19 -3 -16 11 -5 19 7 30 0 30 -9 11 -28 5 -40 3 -28 -7 -3 -4 -3 -48 -8 -22 -10 -8 -15 0zM140 -1686l0 12 11 9 39 7 14 9 2 19 -17 112 -2 48 5 13 18 2 9 -2 5 -5 5 -17 18 -121 2 -38 11 -9 50 5 9 -3 5 -6 0 -18 -14 -7 -90 -7 -60 -11 -9 1zM302 1428l-2 10 29 111 12 32 14 68 15 6 29 -2 21 -9 40 -8 19 -11 3 -14 -7 -11 -14 -2 -51 15 -8 -1 -10 -10 -5 -13 -6 -29 5 -18 52 -19 6 -13 -1 -8 -13 -8 -49 7 -11 -4 -9 -16 -1 -29 17 -11 33 -6 15 -6 5 -9 -8 -18 -12 -5 -10 0 -84 24zM329 -1558l-4 28 1 30 13 38 28 31 45 32 38 3 30 -1 37 -12 38 -31 16 -23 12 -28 0 -48 -20 -50 -37 -31 -48 -20 -57 -2 -48 22 -28 30zM370 -1515l6 44 11 19 21 20 32 8 39 -3 19 -11 25 -24 11 -28 6 -26 -1 -36 -9 -23 -32 -26 -30 -9 -38 4 -18 6 -13 12 -23 39zM530 1525l-7 75 5 8 12 3 12 -3 8 -10 5 -68 5 -16 11 -10 14 -4 17 -11 27 -4 52 59 9 2 26 -6 8 -11 0 -8 -13 -19 -70 -68 -75 -84 -17 -11 -10 4 -6 17 -5 120zM581 -1366l-2 6 5 10 7 4 17 -2 34 -64 19 -42 9 -8 6 2 16 21 45 158 5 6 8 1 15 -16 45 -88 12 -14 19 -40 18 -24 4 -13 -15 -13 -17 -1 -5 4 -53 107 -5 5 -7 0 -13 -24 -45 -158 -7 -11 -14 0 -12 15 -27 64 -16 23zM580 1430l-6 10 -1 10 3 8 13 4 10 -8 1 -9 -10 -12zM670 1294l-1 6 3 12 48 83 36 54 20 40 11 10 11 3 5 -3 15 -8 6 -11 -2 -18 -14 -14 -18 -33 -2 -5 4 -4 8 -2 18 5 72 29 19 -4 18 -13 3 -10 -7 -10 -85 -32 -13 -10 2 -18 9 -21 1 -20 -7 -16 -32 -37 -18 -4 -37 6 -63 36zM740 1295l-6 15 8 22 19 13 8 0 12 -8 9 -13 1 -13 -11 -17 -20 -8zM822 1199l-5 11 1 8 9 11 12 3 48 -31 13 2 58 65 55 73 17 6 8 -2 11 -11 3 -14 -5 -11 -16 -16 -47 -62 -20 -20 -24 -41 9 -18 31 -26 0 -12 -11 -11 -18 1 -77 65zM849 -1226l-5 7 -1 9 4 8 13 8 18 -2 15 -25 37 -45 128 -53 7 -11 -2 -8 -10 -11 -13 -3 -43 23 -25 9 -13 12 -15 -4 -4 -23 11 -66 -1 -16 -13 -14 -26 -9 -11 20 0 48 -6 72 -15 34zM1061 -1035l-3 6 3 13 31 37 45 28 33 -2 29 -13 5 -5 13 -19 7 -21 2 -19 -15 -50 3 -20 8 -13 18 -8 19 7 12 16 8 26 11 5 21 -5 3 -18 -14 -26 -32 -26 -19 -8 -27 -1 -40 19 -11 20 -3 13 0 28 13 43 0 16 -14 22 -27 6 -29 -12 -8 -14 -4 -24 -10 -12 -18 3zM1210 -856l-2 7 3 13 19 17 56 -40 44 -25 52 -38 16 -1 25 34 18 11 12 -4 7 -17 -14 -12 -22 -28 -59 -91 -6 -5 -9 0 -12 7 -1 8 25 42 2 17 -4 8 -68 41zM1262 -782l-4 11 6 12 7 6 79 -1 14 5 14 17 13 34 -4 19 -8 13 -34 26 -7 11 2 15 11 20 8 4 16 -11 6 -13 52 -57 55 -67 30 -20 5 -12 -5 -14 -18 -2 -230 2zM1372 -570l-7 10 0 10 6 15 9 5 71 -23 11 5 -2 14 -53 85 1 17 13 15 17 -11 40 -70 14 -14 7 -2 23 15 21 9 26 2 33 -14 8 -11 7 -27 -2 -20 -13 -48 -13 -25 -10 -8 -60 24zM1411 -753l-6 5 -1 8 8 13 8 3 8 -4 15 -13 1 -8 -5 -5zM1431 -362l0 16 10 13 59 -10 23 5 -13 23 -25 25 -29 41 -1 19 7 13 8 2 12 -7 18 -21 7 -15 49 -61 14 -6 15 5 32 20 51 38 11 2 10 -6 0 -17 -8 -14 -54 -24 -37 -30 3 -8 8 -4 58 -12 4 -6 2 -18 -10 -11 -17 1 -118 25 -70 9 -9 2zM1510 -567l-2 7 8 19 11 10 13 5 10 1 16 -5 18 -21 0 -18 -15 -17 -9 -1 -28 6z';

function uploadEngraving(gl) {
  const atlas = document.createElement('canvas');
  atlas.width = atlas.height = 1024;
  const ctx = atlas.getContext('2d');
  ctx.translate(512,512);
  ctx.scale(1024/3580,1024/3580);
  ctx.fill(new Path2D(engraving),'evenodd');
  gl.texImage2D(gl.TEXTURE_2D,0,gl.RGBA,gl.RGBA,gl.UNSIGNED_BYTE,atlas);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
  gl.generateMipmap(gl.TEXTURE_2D);
}

// SVG fallback only for hosts without WebGL.
function fallbackCase([glass,edges,ring,ink,post,base]) {
  return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 600 600">
<defs>
  <linearGradient id="steel" x2=".8" y2="1">
    <stop stop-color="#47565a"/><stop offset=".17" stop-color="#a9b9ba"/>
    <stop offset=".36" stop-color="#6c797c"/><stop offset=".56" stop-color="#c1caca"/>
    <stop offset=".78" stop-color="#809093"/><stop offset="1" stop-color="#39484b"/>
  </linearGradient>
  <linearGradient id="black"><stop stop-color="#0f1216"/><stop offset=".24" stop-color="#4c5359"/>
    <stop offset=".53" stop-color="#20252a"/><stop offset=".95" stop-color="#050709"/><stop offset="1" stop-color="#32373b"/></linearGradient>
  <linearGradient id="glass" x2="1" y2=".4">
    <stop stop-color="#bbebff" stop-opacity=".18"/><stop offset=".17" stop-color="#dcfaff" stop-opacity=".015"/>
    <stop offset=".71" stop-color="#a4edff" stop-opacity=".01"/><stop offset=".78" stop-color="white" stop-opacity=".09"/>
    <stop offset="1" stop-color="#c7ecff" stop-opacity=".02"/>
  </linearGradient>
</defs>
<g opacity="${edges}"><path d="M40 52L89 26H511L560 52V521L511 473H89L40 521Z" fill="none" stroke="#719499"/>
<path d="M89 26V473M511 26V473M40 52H560" stroke="#bad9df" opacity=".38"/>
</g><g opacity="${base}"><path d="M32 527L80 472H520L568 527V555H32Z" fill="url(#black)" stroke="#72777a"/>
</g><g opacity="${base}"><path d="M32 527H568V546H32Z" fill="#08090b" stroke="#363c42"/>
</g><g opacity="${post}"><path d="M211 510L225 483H375L389 510Z" fill="url(#steel)" stroke="#08090b" stroke-width="4"/>
<path d="M272 435H328V495H272Z" fill="url(#black)" stroke="#8d9290"/>
</g><g opacity="${ring}" transform="translate(300,270)">
 <circle r="182" fill="none" stroke="#151719" stroke-width="50"/>
 <circle r="182" fill="none" stroke="url(#steel)" stroke-width="45"/>
 ${Array.from({length:20},(_,i)=>`<circle r="${161+i*2.2}" fill="none" stroke="#171514" stroke-opacity=".13"/>`).join('')}
 <circle r="202" fill="none" stroke="url(#black)" stroke-width="2"/>
 <circle r="158" fill="none" stroke="url(#steel)" stroke-width="5"/>
</g>
<path opacity="${ring*ink}" d="${engraving}" transform="translate(300 270) scale(.114)" fill="#101518" fill-rule="evenodd"/>
<rect fill-opacity="${glass}" stroke-opacity="${edges*.32}" x="40" y="52" width="520" height="468" fill="url(#glass)" stroke="#b8e7ec" stroke-width="2"/>
<path opacity="${edges}" d="M45 516V56L94 28H507M555 516V56L507 28" fill="none" stroke="#d8faff" stroke-opacity=".35" stroke-width="3"/>
</svg>`;
}

export function createReactor(host, options = {}) {
  let variant = options.variant ?? 'classic';
  let design = getDesign(variant);
  const targetColor = () => state === 'default' ? design.arc : LOOK[state].arc;
  let state = checkState(options.state ?? 'default');
  visualChecks.quality(options.quality ?? 'auto');
  visualChecks.fps(String(options.fps ?? 60));
  let inView = true;
  let paused = false;
  let destroyed = false;
  let frozen = !!options.static;
  let interactive = options.interactive ?? true;
  let stand = !!options.stand;
  let visible = visibleParts(options.hideParts ?? []);
  let flags = effectFlags(options.effect ?? 'normal');
  let view = options.view == null ? null : vector(options.view, VIEW);
  let light = vector(options.light ?? studioLight, LIGHT);
  let usage = options.tokens == null ? null : tokenUsage(options.tokens, options.limit);
  const still = window.matchMedia('(prefers-reduced-motion: reduce)');
  const events = new AbortController();
  const { signal } = events;
  const canvas = document.createElement('canvas');
  canvas.setAttribute('aria-hidden', 'true');
  canvas.style.cssText = 'display:block;width:100%;height:100%';
  const stage = document.createElement('div');
  stage.style.cssText = 'position:relative;width:100%;height:100%';
  const display = document.createElement('img');
  display.alt = 'Proof that Tony Stark has a heart';
  display.style.cssText = 'position:absolute;inset:0;width:100%;height:100%;object-fit:contain;pointer-events:none;z-index:1';
  function syncCase() {
    if (!gl && variant === 'tribute') {
      display.src = 'data:image/svg+xml,' + encodeURIComponent(fallbackCase(visible));
      stage.append(display);
    } else display.remove();
  }
  stage.append(canvas);
  host.append(stage);
  let burst = 0;
  let gl = null;
  let engraved = false;
  let u = {};

  function setup() {
    gl = canvas.getContext('webgl', { alpha: !!options.transparent, antialias: false, powerPreference: 'high-performance' });
    if (!gl) {
      return false;
    }
    const program = gl.createProgram();
    if (!program) return false;
    for (const [type, src] of [
      [gl.VERTEX_SHADER, VERT],
      [gl.FRAGMENT_SHADER, FRAG],
    ]) {
      const shader = gl.createShader(type);
      if (!shader) return false;
      gl.shaderSource(shader, src);
      gl.compileShader(shader);
      if (gl.getShaderParameter(shader, gl.COMPILE_STATUS) !== true) {
        return false;
      }
      gl.attachShader(program, shader);
      gl.deleteShader(shader);
    }
    gl.linkProgram(program);
    if (gl.getProgramParameter(program, gl.LINK_STATUS) !== true) {
      return false;
    }
    gl.useProgram(program);
    // WebGL requires a complete texture even on branches that never sample it.
    gl.bindTexture(gl.TEXTURE_2D,gl.createTexture());
    gl.texImage2D(gl.TEXTURE_2D,0,gl.RGBA,1,1,0,gl.RGBA,gl.UNSIGNED_BYTE,null);
    engraved = false;
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    const at = gl.getAttribLocation(program, 'p');
    gl.enableVertexAttribArray(at);
    gl.vertexAttribPointer(at, 2, gl.FLOAT, false, 0, 0);
    u = Object.fromEntries(UNIFORMS.map((n) => [n, gl.getUniformLocation(program, n)]));
    return true;
  }

  let quality, fps, qualityMode;
  function configure(mode = 'auto', rate = 60) {
    visualChecks.quality(mode);
    visualChecks.fps(String(rate));
    qualityMode = mode;
    fps = Number(rate);
    quality = mode === 'low' ? .75 : mode === 'high' ? 2 :
      Math.min(Math.max(window.devicePixelRatio || 1, 1.25), 1.6);
  }
  configure(options.quality, options.fps);
  let raf = 0;
  let last = 0;
  let slow = 0;
  let time = 0;
  let spin = 0;
  let flow = 0;
  let lite = false; // 해상도를 끝까지 낮춰도 느린 기기: 안쪽 화면에서는 멈춘 장면을 쓴다
  let speed = LOOK[state].speed;
  let power = (still.matches || frozen) ? 1 : 0;
  const arc = [...targetColor()];
  const pointer = [0, 0];
  const lean = [0, 0];

  function draw(fine) {
    if (!gl) {
      return;
    }
    // 멈춰 둘 장면은 한 번만 그리므로 촘촘하게(최대 약 400만 화소), 계속 움직이는 안쪽 화면의 배경은 가볍게 그린다
    const area = host.clientWidth * host.clientHeight;
    let scale = interactive ? quality : Math.min(quality, 1.25);
    if (fine && qualityMode !== 'low') {
      scale = Math.min(2, Math.sqrt(4e6 / area));
    }
    scale = Math.min(scale, Math.sqrt(4e6 / area));
    const w = Math.max(1, Math.round(host.clientWidth * scale));
    const h = Math.max(1, Math.round(host.clientHeight * scale));
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
    }
    const layout = options.layout ?? (stand && (visible[4] || visible[5]) ? mounted : centered);
    const tribute = variant === 'tribute';
    const at = tribute ? {x:host.clientWidth/2, y:host.clientHeight/2, dim:1}
      : layout(host.clientWidth, host.clientHeight);
    if (!tribute && stand && (visible[4] || visible[5]) && view && !options.layout) at.r *= .9;
    const [yaw,pitch] = view ?? [14,9];
    if (tribute) {
      if (!engraved) {
        uploadEngraving(gl);
        engraved = true;
      }
      // Project all eight corners using the same camera as the fragment shader.
      const a = yaw*Math.PI/180, b = pitch*Math.PI/180;
      let extent = 0;
      for (const x of [-1.74,1.74]) for (const y of [-1.87,1.84]) for (const z of [-1.34,1.34]) {
        const depth = z*Math.cos(a)-x*Math.sin(a);
        const scale = 10/(10-y*Math.sin(b)-depth*Math.cos(b));
        extent = Math.max(extent, scale*Math.abs(x*Math.cos(a)+z*Math.sin(a)),
          scale*Math.abs(y*Math.cos(b)-depth*Math.sin(b)));
      }
      const bare = !visible[0] && !visible[1] && !visible[4] && !visible[5];
      if (bare) extent = visible[2] ? 1.34 : 1.09;
      at.r = Math.min(host.clientWidth,host.clientHeight)*.455/extent;
    }
    gl.viewport(0, 0, w, h);
    gl.uniform2f(u.uRes, w, h);
    gl.uniform2f(u.uCenter, at.x * scale, h - at.y * scale);
    gl.uniform1f(u.uRadius, at.r * scale);
    if (view) gl.uniform2f(u.uTilt, view[0]*Math.PI/180, view[1]*Math.PI/180);
    else if (tribute) gl.uniform2f(u.uTilt,yaw*Math.PI/180,pitch*Math.PI/180);
    else gl.uniform2f(
      u.uTilt,
      at.tilt[0] + lean[0] * 0.16 + Math.sin(time * 0.31) * 0.07,
      at.tilt[1] + lean[1] * 0.12 + Math.sin(time * 0.23 + 1) * 0.045,
);
    gl.uniform1f(u.uTime, time);
    gl.uniform1f(u.uSpin, spin);
    gl.uniform1f(u.uFlow, flow);
    gl.uniform1f(u.uPower, state === 'offline' ? .08 : power);
    gl.uniform1f(u.uBurst, burst);
    gl.uniform1f(u.uDim, at.dim);
    gl.uniform3fv(u.uArc, arc);
    gl.uniform3fv(u.uDesign, design.geometry);
    gl.uniform4fv(u.uCase, visible.subarray(0,4));
    gl.uniform2fv(u.uMount, visible.subarray(4));
    gl.uniform1f(u.uStand, tribute ? -1 : stand ? 1 : 0);
    gl.uniform3fv(u.uLight, light);
    gl.uniform3fv(u.uFxA, flags.subarray(0,3));
    gl.uniform3fv(u.uFxB, flags.subarray(3,6));
    gl.uniform3fv(u.uFxC, flags.subarray(6,9));
    gl.uniform3fv(u.uFxD, flags.subarray(9,12));
    gl.uniform1f(u.uDetail, fine || qualityMode === 'high' ? 1 : 0);
    gl.uniform1f(u.uClear, options.transparent ? 1 : 0);
    gl.uniform1f(u.uUsage, usage?.ratio ?? -1);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  }

  const settled = () => power >= 1 && burst === 0 && arc.every((v, i) => Math.abs(v - targetColor()[i]) < 0.004);

  function run() {
    if (raf !== 0 || !gl || document.hidden || !inView || paused || destroyed || !host.clientWidth || !host.clientHeight) {
      return;
    }
    if (still.matches || frozen || state === "offline") {
      power = 1;
      burst = 0;
      arc.splice(0, 3, ...targetColor());
      draw(true);
      return;
    }

    raf = requestAnimationFrame(frame);
  }

  function frame(now) {
    raf = 0;
    const foreground = interactive;
    const gap = now - last;
    // 안쪽 화면의 배경은 초당 30장이면 충분하다
    if (gap < 1000 / Math.min(fps, foreground ? 60 : 30) - 1.5) {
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
      arc[i] += (targetColor()[i] - arc[i]) * Math.min(1, dt * 3.5);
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
      slow = gap > Math.max(1200 / fps, foreground ? 20 : 40) ? slow + 1 : Math.max(0, slow - 0.5);
    }
    if (slow > 14) {
      if (quality > 0.5) {
        quality = Math.max(0.5, Math.min(quality, foreground ? quality : 1.25) * 0.8);
      } else {
        lite = true;
      }
      slow = 0;
    }
    const moving = !lite || foreground || state === 'pending' || !settled();
    draw(!moving);
    if (moving) {
      run();
    }
  }


  function refresh() {
    cancelAnimationFrame(raf);
    raf = 0;
    last = performance.now();
    run();
  }

  const resize = new ResizeObserver(refresh);
  resize.observe(host);
  const visibility = typeof IntersectionObserver === 'undefined' ? null :
    new IntersectionObserver(entries => {
      inView = entries.at(-1).isIntersecting;
      refresh();
    });
  visibility?.observe(host);
  (options.pointerTarget ?? host).addEventListener('pointermove', (event) => {
    const rect = host.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    pointer[0] = (event.clientX - rect.left) / rect.width * 2 - 1;
    pointer[1] = (event.clientY - rect.top) / rect.height * 2 - 1;
  }, { signal, passive: true });
  document.addEventListener('visibilitychange', refresh, { signal });
  still.addEventListener('change', refresh, { signal });

  const fallback = document.createElement('img');
  fallback.alt = '';
  fallback.style.cssText = 'display:block;width:100%;height:100%;object-fit:contain';
  function showFallback() {
    gl = null;
    syncCase();
    const color = state === 'default' ? design.css : LOOK[state].css;
    const tribute = variant === 'tribute';
    const base = stand && !tribute ? `<path opacity="${visible[4]}" d="M4 47L16 75H48L60 47" stroke="#76828d" stroke-width="5" fill="none"/>
      <g opacity="${visible[5]}"><rect x="3" y="72" width="58" height="9" rx="4" fill="#434d5a"/>
      <path d="M5 77H59" stroke="${color}"/></g>` : '';
    const meter = usage ? `<circle cx="32" cy="32" r="35" pathLength="100" transform="rotate(135 32 32)"
      stroke="${color}" fill="none" stroke-width="1.5" stroke-dasharray="${75 * usage.ratio} 100"/>` : '';
    const svg = reactorIcon(state, variant)
      .replace('stroke="url(#m)"', visible[2] ? 'stroke="url(#m)"' : 'stroke="none"')
      .replace('0 0 64 64', tribute ? '-30 -24 124 124' : stand ? '-16 -7 96 96' : '-5 -5 74 74')
      .replace('</svg>', base + meter + '</svg>');
    fallback.src = 'data:image/svg+xml,' + encodeURIComponent(svg);
    canvas.style.display = 'none';
    if (!fallback.parentNode) stage.append(fallback);
  }
  canvas.addEventListener('webglcontextlost', (event) => {
    event.preventDefault();
    cancelAnimationFrame(raf);
    raf = 0;
    showFallback();
  }, { signal });
  canvas.addEventListener('webglcontextrestored', () => {
    if (!setup()) return showFallback();
    fallback.remove();
    syncCase();
    canvas.style.display = 'block';
    refresh();
  }, { signal });
  if (!setup()) showFallback();
  refresh();

  return {
    setPerformance(mode, rate) {
      configure(mode, rate);
      slow = 0;
      lite = false;
      refresh();
    },
    setEffect(name) {
      flags = effectFlags(name);
      refresh();
    },
    setView(value) {
      view = value == null ? null : vector(value, VIEW);
      refresh();
    },
    setLight(value) {
      light = vector(value ?? studioLight, LIGHT);
      refresh();
    },
    setHiddenParts(names) {
      if (destroyed) return;
      visible = visibleParts(names);
      if (!gl) showFallback();
      refresh();
    },
    setStand(value) {
      if (destroyed) return;
      stand = !!value;
      if (!gl) showFallback();
      refresh();
    },
    setUsage(value, limit) {
      if (destroyed) return;
      usage = value == null ? null : tokenUsage(value, limit);
      if (!gl) showFallback();
      refresh();
    },
    setVariant(next) {
      if (destroyed) return;
      design = getDesign(next);
      variant = next;
      syncCase();
      if (!gl) showFallback();
      refresh();
    },
    setState(next) {
      if (destroyed) return;
      checkState(next);
      if (state === 'pending' && (next === 'success' || next === 'error')) burst = 0.001;
      state = next;
      if (!gl) showFallback();
      refresh();
    },
    setStatic(value) {
      frozen = value;
      refresh();
    },
    setPaused(value) {
      paused = value;
      refresh();
    },
    setInteractive(value) {
      interactive = value;
      refresh();
    },
    destroy() {
      if (destroyed) return;
      destroyed = true;
      events.abort();
      resize.disconnect();
      visibility?.disconnect();
      cancelAnimationFrame(raf);
      gl?.getExtension('WEBGL_lose_context')?.loseContext();
      gl = null;
      stage.remove();
      fallback.remove();
    },
  };
}

// Optional custom element. Importing this module in Node does not touch the DOM.
export function defineReactor() {
  if (customElements.get('arc-reactor')) return;
  customElements.define('arc-reactor', class extends HTMLElement {
    static observedAttributes = ['transparent', 'fps', 'quality', 'state', 'static', 'variant', 'stand', 'tokens', 'limit', 'effect', 'view', 'light', 'hide-parts', 'no-gauge', 'show-usage'];
    #instance;

    constructor() {
      super();
      this.attachShadow({ mode: 'open' }).innerHTML =
        '<style>:host{display:block;position:relative;width:100%;aspect-ratio:1}div{width:100%;height:100%}output{position:absolute;right:4%;bottom:3%;z-index:2;color:var(--accent,#aff3ff);font:12px monospace;pointer-events:none}</style><div></div><output part="usage"></output>';
    }

    connectedCallback() {
      this.#instance ??= createReactor(this.shadowRoot.querySelector('div'), {
        transparent: this.hasAttribute('transparent'),
        quality: this.getAttribute('quality') ?? 'auto',
        fps: Number(this.getAttribute('fps') ?? 60),
        hideParts: this.getAttribute('hide-parts'),
        view: this.getAttribute('view'),
        light: this.getAttribute('light'),
        effect: this.getAttribute('effect') ?? 'normal',
        stand: this.hasAttribute('stand'),
        variant: this.getAttribute('variant') ?? 'classic',
        state: this.getAttribute('state') ?? 'default',
        static: this.hasAttribute('static'),
      });
      this.#syncUsage();
    }

    #syncUsage() {
      const tokens = this.getAttribute('tokens');
      const limit = this.getAttribute('limit');
      if (!this.#instance) return;
      let data = null;
      if (tokens !== null && limit !== null) {
        try {
          if (!/^\d+$/.test(tokens) || !/^\d+$/.test(limit)) throw new RangeError();
          data = tokenUsage(Number(tokens), Number(limit));
        } catch {
          this.dispatchEvent(new CustomEvent('reactor-error', {detail:'usage'}));
        }
      }
      this.#instance.setUsage(this.hasAttribute('no-gauge') ? null : data?.used, data?.limit);
      this.shadowRoot.querySelector('output').textContent = data && this.hasAttribute('show-usage')
        ? (100 * data.used / data.limit).toFixed(1) + '% USED' : '';
    }

    setUsage(value, limit) {
      if (value == null) return this.removeAttribute('tokens');
      const { used } = tokenUsage(value, limit);
      if (this.getAttribute('limit') !== String(limit)) this.setAttribute('limit', String(limit));
      if (this.getAttribute('tokens') !== String(used)) this.setAttribute('tokens', String(used));
    }

    attributeChangedCallback(name, previous, value) {
      if (value !== null && Object.hasOwn(visualChecks,name) && !['stand','static','transparent'].includes(name)) {
        try { visualChecks[name](value); } catch {
          this.removeAttribute(name);
          this.dispatchEvent(new CustomEvent('reactor-error', {detail:name}));
          return;
        }
      }
      if (name === 'transparent') {
        if (this.#instance && (value === null) !== (previous === null)) {
          this.disconnectedCallback();
          this.connectedCallback();
        }
      } else if (name === 'fps' || name === 'quality')
        this.#instance?.setPerformance(this.getAttribute('quality') ?? 'auto',Number(this.getAttribute('fps') ?? 60));
      else if (name === 'state') this.#instance?.setState(value ?? 'default');
      else if (name === 'variant') this.#instance?.setVariant(value ?? 'classic');
      else if (name === 'hide-parts') this.#instance?.setHiddenParts(value ?? []);
      else if (name === 'view') this.#instance?.setView(value);
      else if (name === 'light') this.#instance?.setLight(value);
      else if (name === 'effect') this.#instance?.setEffect(value ?? 'normal');
      else if (name === 'stand') this.#instance?.setStand(value !== null);
      else if (['tokens','limit','no-gauge','show-usage'].includes(name)) this.#syncUsage();
      else this.#instance?.setStatic(value !== null);
    }

    disconnectedCallback() {
      this.#instance?.destroy();
      this.#instance = undefined;
    }
  });
}
