<script lang="ts">
  import { onMount } from 'svelte';
  import { apiFetch } from '../../../src/lib/api';

  let novels: { id: number; title: string }[] = [];

  onMount(async () => {
    try {
      novels = await apiFetch('/api/novels');
    } catch (error) {
      console.error('Error fetching novels:', error);
    }
  });
</script>

<h1>小説一覧</h1>

{#if novels.length > 0}
  <ul>
    {#each novels as novel}
      <li><a href="/novels/{novel.id}">{novel.title}</a></li>
    {/each}
  </ul>
{:else}
  <p>小説がありません。</p>
{/if}

<a href="/novels/new">新しい小説を作成</a>
