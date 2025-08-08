<script lang="ts">
  import EditorText from '../../../src/lib/components/EditorText.svelte';
  import { apiFetch } from '../../../src/lib/api';

  let title = '';
  let content = '';

  async function createNovel() {
    try {
      const response = await apiFetch('/api/novels', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ title, content }),
      });
      console.log('Novel created:', response);
      // Optionally redirect or show success message
    } catch (error) {
      console.error('Error creating novel:', error);
      // Show error message
    }
  }
</script>

<h1>新しい小説を作成</h1>

<form on:submit|preventDefault={createNovel}>
  <label>
    タイトル:
    <input type="text" bind:value={title} required />
  </label>
  <label>
    本文:
    <EditorText bind:value={content} />
  </label>
  <button type="submit">作成</button>
</form>
