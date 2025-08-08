<script lang="ts">
import { safeSanitize } from './sanitize';
export let mode: 'text'|'html' = 'text';
export let text = '';     // 素テキスト
export let html = '';     // 変換済みHTML（例：Markdown→HTML）
$: safe = mode === 'html' ? safeSanitize(html) : '';
</script>

{#if mode === 'text'}
<div class="novel-body">{text}</div>
{:else}
{ @html safe}
{/if}

<style>
.novel-body {
white-space: pre-wrap;
word-break: break-word;
line-height: 2;
font: 18px/2 "Noto Serif JP","Yu Mincho",serif;
}
</style>
