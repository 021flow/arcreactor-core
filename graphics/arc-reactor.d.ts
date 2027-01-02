export type ReactorPart = 'glass' | 'edges' | 'ring' | 'engraving' | 'post' | 'base';
export const parts: readonly ReactorPart[];
export type ReactorVariant = 'tribute' | 'classic' | 'delta' | 'hex' | 'halo' | 'nova';
export type ReactorState = 'default' | 'pending' | 'success' | 'error' | 'idle' | 'thinking' | 'streaming' | 'charging' | 'warning' | 'offline';
export type ReactorEffect = 'normal' | 'breathe' | 'scan' | 'ripple' | 'lightning' | 'orbit' | 'crackle' | 'aurora' | 'starlight' | 'flare' | 'helix' | 'prism' | 'corona';
export const effects: readonly ReactorEffect[];
export const states: readonly ReactorState[];
export type TokenCounts = { total_tokens: number }
  | { input_tokens: number; output_tokens: number }
  | { prompt_tokens: number; completion_tokens: number };
export type Usage = number | TokenCounts | { usage: TokenCounts };
export function tokenUsage(value: Usage, limit: number): { used: number; limit: number; ratio: number };
export interface UsageMeter {
  setUsage(value: Usage, limit: number): void;
  setUsage(value: null): void;
}
declare global {
  interface HTMLElementTagNameMap {
    'arc-reactor': HTMLElement & UsageMeter;
  }
}
export type Quality = 'auto' | 'low' | 'high';
export type FPS = 15 | 30 | 60;
export interface Preset { version: 1; attributes: Record<string,string> }
export function exportPreset(element: HTMLElement): Preset;
export function applyPreset(element: HTMLElement, preset: Preset): void;
export function readUsage(text: string, jsonl?: boolean, lastTurn?: boolean): number;
export interface ReactorOptions {
  transparent?: boolean;
  quality?: Quality;
  fps?: FPS;
  effect?: ReactorEffect | readonly ReactorEffect[];
  view?: [number, number];
  light?: [number, number, number];
  stand?: boolean;
  hideParts?: readonly ReactorPart[];
  tokens?: Usage;
  limit?: number;
  variant?: ReactorVariant;
  state?: ReactorState;
  static?: boolean;
  pointerTarget?: HTMLElement | Window;
  /** Prefer continuous rendering over the adaptive background mode. */
  interactive?: boolean;
  layout?: (width: number, height: number) => {
    x: number; y: number; r: number; tilt: number[]; dim: number;
  };
}
export interface Reactor extends UsageMeter {
  setPerformance(quality: Quality, fps: FPS): void;
  setEffect(effect: ReactorEffect | readonly ReactorEffect[]): void;
  setView(value: [number, number] | null): void;
  setLight(value: [number, number, number] | null): void;
  setHiddenParts(parts: readonly ReactorPart[]): void;
  setStand(value: boolean): void;
  setVariant(variant: ReactorVariant): void;
  setState(state: ReactorState): void;
  setStatic(value: boolean): void;
  setPaused(value: boolean): void;
  setInteractive(value: boolean): void;
  destroy(): void;
}
export function createReactor(host: HTMLElement, options?: ReactorOptions): Reactor;
export function reactorIcon(state?: ReactorState, variant?: ReactorVariant): string;
export function defineReactor(): void;
