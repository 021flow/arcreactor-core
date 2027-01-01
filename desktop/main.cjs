const {app, BrowserWindow, Menu, powerMonitor, screen, dialog, ipcMain} = require('electron');
const path = require('node:path');
const fs = require('node:fs');
if(process.argv.includes('--smoke-test')) app.setPath('userData',path.join(app.getPath('temp'),'arc-reactor-smoke'));
const settings = path.join(app.getPath('userData'), 'window.json');
let win;
let last;
let subscription = 0;
function save() {
  fs.mkdirSync(app.getPath('userData'),{recursive:true});
  fs.writeFileSync(settings,JSON.stringify({...win.getBounds(),pinned:win.isAlwaysOnTop()}));
}
function stop() {
  subscription++;
  clearTimeout(last);
}
async function follow() {
  const {canceled,filePaths} = await dialog.showOpenDialog(win, {
    properties:['openFile'],filters:[{name:'Token usage',extensions:['json','jsonl']}]
  });
  if (canceled) return;
  stop();
  win.webContents.send("count",null);
  const id = subscription;
  const file = filePaths[0];
  let modified;
  async function poll() {
    try {
      const stat = await fs.promises.stat(file);
      if (id !== subscription) return;
      if (stat.size > 4194304 && !/\.jsonl$/i.test(file)) throw new RangeError();
      const revision = [stat.ino,stat.size,stat.mtimeMs].join("-");
      if (modified !== revision) {
        const handle = await fs.promises.open(file,'r');
        try {
          const bytes = Buffer.alloc(Math.min(stat.size,4194304));
          const {bytesRead}=await handle.read(bytes,0,bytes.length,stat.size-bytes.length);
          if (bytesRead!==bytes.length) throw new Error();
          const {readUsage} = await import('./arc-reactor.mjs');
          const count = readUsage(bytes.toString(), /\.jsonl$/i.test(file));
          if (id!==subscription) return;
          win.webContents.send('count',count);
          modified=revision;
        } finally {await handle.close();}
      }
    } catch {
      modified=undefined;
      if (id===subscription) win.webContents.send('count',-1);
    }
    if (id===subscription) last=setTimeout(poll,3000);
  }
  poll();
}
function controls() {
  Menu.buildFromTemplate([
    {label:'Always on top', type:'checkbox',checked:win.isAlwaysOnTop(),click:item=>win.setAlwaysOnTop(item.checked)},
    {label:'Start at login',type:'checkbox',checked:app.getLoginItemSettings().openAtLogin,
      enabled:app.isPackaged && ['darwin','win32'].includes(process.platform),
      click:item=>app.setLoginItemSettings({openAtLogin:item.checked})},
    {label:'Size',submenu:[260,360,480,640].map(n=>({label:String(n),click:()=>win.setSize(n,n)}))},
    {label:'Follow usage file…',click:follow},
    {label:'Disconnect meter',click:()=>{stop(); win.webContents.send('count',null);}},
    {label:'Minimize',click:()=>win.minimize()},
    {label:'Quit',click:()=>app.quit()}
  ]).popup({window:win});
}
app.whenReady().then(()=>{
  let saved={};
  try {saved=JSON.parse(fs.readFileSync(settings,'utf8'));} catch {}
  if (!saved || typeof saved !== 'object') saved={};
  const size=Number.isInteger(saved.width)?Math.min(800,Math.max(240,saved.width)):360;
  const visible=Number.isInteger(saved.x) && Number.isInteger(saved.y) && screen.getAllDisplays().some(({workArea:r})=>
    saved.x>=r.x && saved.y>=r.y && saved.x+size<=r.x+r.width && saved.y+56<=r.y+r.height);
  win=new BrowserWindow({
    width:size,height:size,...(visible?{x:saved.x,y:saved.y}:{}),
    frame:false,transparent:true,resizable:false,alwaysOnTop:saved.pinned!==false,
    webPreferences:{preload:path.join(__dirname,'preload.cjs'),contextIsolation:true,sandbox:true,nodeIntegration:false}
  });
  function recover() {
    if (win.isDestroyed()) return;
    const bounds=win.getBounds();
    const area=screen.getDisplayMatching(bounds).workArea;
    const width=Math.min(bounds.width,area.width,area.height);
    const x=Math.max(area.x,Math.min(bounds.x,area.x+area.width-width));
    const y=Math.max(area.y,Math.min(bounds.y,area.y+area.height-width));
    win.setBounds({x,y,width,height:width});
  }
  screen.on('display-removed',recover);
  screen.on('display-metrics-changed',recover);
  powerMonitor.on('resume',recover);
  win.once('ready-to-show',recover);
  win.setMenu(null);
  win.webContents.setWindowOpenHandler(()=>({action:'deny'}));
  win.webContents.on('will-navigate',e=>e.preventDefault());
  ipcMain.on('controls',controls);
  ipcMain.on('dismiss',()=>app.quit());
  win.webContents.on('context-menu',controls);
  win.on('close',()=>{stop();save();});
  win.loadFile('index.html');
  if (process.argv.includes('--smoke-test')) {
    const timeout=setTimeout(()=>app.exit(2),20000);
    win.webContents.once('did-finish-load',async()=>{
      try {
        const ready=await win.webContents.executeJavaScript(`(async()=>{
          const el=document.querySelector("arc-reactor");
          await customElements.whenDefined("arc-reactor");
          el.setUsage(38,100);
          const gauge=document.querySelector('[data-gauge]');
          const previous=el.hasAttribute('no-gauge');
          gauge.click();
          if(el.hasAttribute('no-gauge')===previous) return false;
          gauge.click();
          const reading=document.querySelector('[data-reading]');
          if(!el.hasAttribute('show-usage')) reading.click();
          if(el.shadowRoot.querySelector('output').textContent!=='38.0% USED') return false;
          reading.click();
          document.getElementById("fx").click();
          document.querySelector("[data-only]").click();
          if(!el.getAttribute("hide-parts")?.includes("glass"))return false;
          document.querySelector("[data-all]").click();
          if(el.hasAttribute("hide-parts"))return false;
          document.querySelector("[data-clear]").click();
          document.querySelector("[data-effect=orbit]").click();
          document.querySelector("[data-effect=crackle]").click();
          document.querySelector("[data-effect=aurora]").click();
          document.querySelector("[data-view]").click();
          const lamp=document.querySelectorAll("#visuals input")[2];
          lamp.value=45;
          lamp.dispatchEvent(new Event("input"));
          if(el.getAttribute("effect")!=="orbit crackle aurora" || el.getAttribute("view")!=="0 0" ||
            !el.getAttribute("light").startsWith("0.45 ")) return false;
          const image=el.shadowRoot.querySelector("img");
          const canvas=el.shadowRoot.querySelector("canvas");
          if (image) await image.decode();
          const drawn=image ? image.naturalWidth>0 : canvas.width>0 && !!canvas.getContext("webgl");
          return drawn && el.getAttribute("tokens")==="38";
        })()`);
        clearTimeout(timeout);
        app.exit(ready && win.isAlwaysOnTop() ? 0 : 3);
      } catch { app.exit(4); }
    });
  }
});
app.on('window-all-closed',()=>app.quit());
