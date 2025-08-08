<script lang="ts">
  import { onMount } from 'svelte';

  export let value = '';
  export let placeholder = 'ここに本文を…';
  export let maxLength = 200000; // 必要に応じて
  export let autosaveKey = 'novel:draft';

  let ta: HTMLTextAreaElement;
  let charCount = 0;
  let lineCount = 0;
  let composing = false; // IME配慮

  const autosave = (() => {
    let t: number | undefined;
    return () => {
      window.clearTimeout(t);
      t = window.setTimeout(() => {
        try { localStorage.setItem(autosaveKey, value); } catch {}
      }, 400);
    };
  })();

  function resize() {
    if (!ta) return;
    ta.style.height = 'auto';
    ta.style.height = ta.scrollHeight + 'px';
  }

  function updateStats() {
    charCount = value.length;
    lineCount = value.split('\n').length;
  }

  function onInput() {
    // 正規化（CRLF→LF）
    value = value.replace(/\r\n/g, '\n');
    resize();
    updateStats();
    autosave();
  }

  function onKeydown(e: KeyboardEvent) {
    // Tabで字下げ（小説には便利）
    if (e.key === 'Tab') {
      e.preventDefault();
      const start = ta.selectionStart;
      const end = ta.selectionEnd;
      const before = value.slice(0, start);
      const after  = value.slice(end);
      value = `${before}\t${value.slice(start, end)}${after}`;
      queueMicrotask(() => {
        ta.selectionStart = ta.selectionEnd = start + 1;
        onInput();
      });
    }
    // Ctrl/Cmd+Sで明示保存
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
      e.preventDefault();
      try { localStorage.setItem(autosaveKey, value); } catch {}
    }
  }

  onMount(() => {
    // 下書き復元（必要なら削って）
    const saved = localStorage.getItem(autosaveKey);
    if (saved && !value) value = saved;
    resize();
    updateStats();
  });
</script>

<div class="editor"> 
  <textarea
    bind:this={ta}
    bind:value
    {placeholder}
    maxlength={maxLength}
    rows="1"
    class="editor__ta"
    on:input={onInput}
    on:keydown={onKeydown}
    on:compositionstart={() => composing = true}
    on:compositionend={() => {
      composing = false;
      onInput();
    }}
  />
  <div class="editor__meta">
    <span>{charCount} 文字</span>
    <span> / {lineCount} 行</span>
    <span>（自動保存）</span>
  </div>
</div>

<style>
  .editor { display: grid; gap: .5rem; }
  .editor__ta {
    width: 100%;
    min-height: 12rem;
    resize: none;           /* JSで伸縮 */
    line-height: 1.9;
    padding: 1rem;
    border: 1px solid #ddd;
    border-radius: .5rem;
    font: 16px/1.9 "Noto Serif JP", "Yu Mincho", serif;
    white-space: pre-wrap;  /* 入力時も折返し */
    word-break: break-word;
  }
  .editor__meta { 
    font-size: .85rem;
    color: #666;
    display: flex; gap: .75rem;
  }
</style>
