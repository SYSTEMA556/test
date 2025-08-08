<!-- src/routes/admin/Dashboard.svelte -->
<script>
  import { onMount } from 'svelte';
  let stats = { users: 0, novels: 0 };

  onMount(async () => {
    // Replace with actual API call
    stats = { users: 123, novels: 456 };
  });
</script>

<div class="grid grid-cols-2 gap-4">
  <div class="p-4 shadow">
    <h2>登録ユーザー数</h2>
    <p class="text-2xl">{stats.users}</p>
  </div>
  <div class="p-4 shadow">
    <h2>投稿小説数</h2>
    <p class="text-2xl">{stats.novels}</p>
  </div>
</div>
