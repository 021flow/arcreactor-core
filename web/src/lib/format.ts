import { i18n } from '~/compositions/useI18n';

const locale = () => i18n.global.locale.value;

// 1분 넘으면 분·초, 1시간 넘으면 시간·분까지만 보여 준다
export function duration(seconds: number): string {
  const s = Math.max(0, Math.round(seconds));
  const f = new Intl.DurationFormat(locale(), { style: 'narrow', secondsDisplay: s < 60 ? 'always' : 'auto' });
  if (s < 3600) {
    return f.format({ minutes: Math.floor(s / 60), seconds: s % 60 });
  }
  return f.format({ hours: Math.floor(s / 3600), minutes: Math.floor((s % 3600) / 60) });
}

export function milliseconds(ms: number): string {
  return ms < 1000 ? `${Math.round(ms)}ms` : duration(ms / 1000);
}

export function bytes(n: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let i = 0;
  let v = n;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toLocaleString(locale(), { maximumFractionDigits: v < 10 && i > 0 ? 1 : 0 })} ${units[i]}`;
}

export function percent(v: number): string {
  return v.toLocaleString(locale(), { style: 'percent', maximumFractionDigits: 0 });
}

export function dateTime(unix: number): string {
  return new Date(unix * 1000).toLocaleString(locale(), { dateStyle: 'medium', timeStyle: 'medium' });
}

const STEPS: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 31536000],
  ['month', 2592000],
  ['day', 86400],
  ['hour', 3600],
  ['minute', 60],
];

export function relative(unix: number, nowMs: number): string {
  const s = Math.round(unix - nowMs / 1000);
  for (const [unit, size] of STEPS) {
    if (Math.abs(s) >= size) {
      return new Intl.RelativeTimeFormat(locale(), { numeric: 'auto' }).format(Math.trunc(s / size), unit);
    }
  }
  return i18n.global.t('time.just_now');
}
