<!-- src/routes/admin/ModerationPage.svelte -->
<script>
  import { onMount } from 'svelte';
  let queue = [];

  async function load() {
    // Replace with actual API call
    queue = [{id: 1, title: 'Test Novel'}];
  }
  async function act(id, ok) {
    // Replace with actual API call
    console.log('Moderating', id, ok);
    load();
  }
  onMount(load);
</script>

<ul>
  {#each queue as n}
    <li class="mb-2">
      <strong>{n.title}</strong>
      <button on:click={()=>act(n.id, true)}>承認</button>
      <button on:click={()=>act(n.id, false)}>却下</button>
    </li>
  {/each}
</ul>
