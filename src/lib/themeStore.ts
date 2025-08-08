// src/lib/themeStore.ts
import { writable } from 'svelte/store';

const stored = typeof window !== 'undefined' ? localStorage.getItem('theme') || 'light' : 'light';
const theme = writable(stored);
theme.subscribe((v) => {
  if (typeof window !== 'undefined') {
    localStorage.setItem('theme', v)
  }
});

export default theme;
