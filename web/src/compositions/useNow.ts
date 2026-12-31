import { useIntervalFn } from '@vueuse/core';
import { ref } from 'vue';

// 화면 전체가 같은 시계를 쓴다. 탭이 가려지면 브라우저가 알아서 늦춘다.
const now = ref(Date.now());
useIntervalFn(() => {
  now.value = Date.now();
}, 1000);

export const useNow = () => now;
