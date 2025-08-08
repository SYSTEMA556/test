<script lang="ts">
  import { onMount } from 'svelte';
  import { page } from '$app/stores';
  import { apiFetch } from '../../../../src/lib/api';
  import NovelBody from '../../../../src/lib/components/NovelBody.svelte';

  let novel: { id: number; title: string; content: string } | null = null;

  onMount(async () => {
    const id = $page.params.id;
    try {
      novel = await apiFetch(`/api/novels/${id}`);
    } catch (error) {
      console.error(`Error fetching novel ${id}:`, error);
    }
  });
</script>

{#if novel}
  <h1>{novel.title}</h1>
  <NovelBody text={novel.content} />
{:else}
  <p>小説を読み込み中...</p>
{/if}
