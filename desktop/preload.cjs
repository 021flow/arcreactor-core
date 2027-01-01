const {contextBridge,ipcRenderer}=require('electron');
contextBridge.exposeInMainWorld('widget',{
  controls:()=>ipcRenderer.send('controls'),
  quit:()=>ipcRenderer.send('dismiss'),
  onCount:fn=>ipcRenderer.on('count',(_,n)=>fn(n))
});
