<template>
  <ModalBox v-if="question" width="26rem" @close="question?.answer(false)">
    <form class="flex flex-col gap-2 p-5" @submit.prevent="question.answer(true)">
      <h2 class="text-base font-semibold">{{ question.title }}</h2>
      <p v-if="question.text" class="text-ink-2 text-sm">{{ question.text }}</p>
      <div class="mt-3 flex justify-end gap-2">
        <button type="button" class="btn" @click="question.answer(false)">{{ $t('arc.common.close') }}</button>
        <button type="submit" class="btn" :class="question.danger ? 'btn-danger' : 'btn-primary'">
          {{ question.action }}
        </button>
      </div>
    </form>
  </ModalBox>
</template>

<script lang="ts" setup>
import { question } from '~/compositions/useConfirm';

import ModalBox from './ModalBox.vue';
</script>
