import React,{useEffect,useRef} from 'react';
import {createRoot} from 'react-dom/client';
import {createReactor} from '@021flow/arcreactor-core';

function Reactor(){
  const host=useRef(null);
  useEffect(()=>{
    const instance=createReactor(host.current,{variant:'halo',fps:30,transparent:true});
    return ()=>instance.destroy();
  },[]);
  return <div ref={host} style={{width:'min(100%,360px)',aspectRatio:'1.5'}}/>;
}
createRoot(document.getElementById('app')).render(<Reactor/>);
