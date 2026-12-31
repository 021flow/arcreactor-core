import { shallowRef } from 'vue';

export interface Question {
  title: string;
  text?: string;
  action: string;
  danger?: boolean;
  answer: (ok: boolean) => void;
}

export const question = shallowRef<Question>();

export async function confirmAction(q: Omit<Question, 'answer'>): Promise<boolean> {
  question.value?.answer(false);
  return new Promise((resolve) => {
    question.value = {
      ...q,
      answer(ok) {
        question.value = undefined;
        resolve(ok);
      },
    };
  });
}
