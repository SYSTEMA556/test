<!-- src/routes/admin/IPBanPage.svelte -->
<script>
  import { onMount } from 'svelte';
  let list = [], newIp = '';

  async function load() {
    // Replace with actual API call
    list = [{id: 1, ip: '127.0.0.1'}];
  }
  async function add() {
    // Replace with actual API call
    console.log('Adding', newIp);
    newIp = '';
    load();
  }
  onMount(load);
</script>

<input bind:value={newIp} placeholder="禁止するIPを入力" />
<button on:click={add}>追加</button>

<ul class="mt-4">
  {#each list as item}
    <li>
      {item.ip}
      <button on:click={async()=>{
        // Replace with actual API call
        console.log('Deleting', item.id);
        load();
      }}>削除</button>
    </li>
  {/each}
</ul>
