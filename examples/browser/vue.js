import {createApp,h,ref,onMounted,onUnmounted} from 'vue';
import {createReactor} from '@021flow/arcreactor-core';

createApp({
  setup(){
    const host=ref();
    let reactor;
    onMounted(()=>{ reactor=createReactor(host.value,{variant:'nova',quality:'low'}); });
    onUnmounted(()=>reactor?.destroy());
    return ()=>h('div',{ref:host,style:{width:'min(100%,360px)',aspectRatio:'1'}});
  }
}).mount('#app');
