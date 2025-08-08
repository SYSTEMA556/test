<!-- src/routes/admin/+layout.svelte -->
<script>
  import { onMount } from 'svelte';
  // Dummy auth check
  async function checkAuth() {
    return true;
  }

  onMount(async () => {
    const ok = await checkAuth();
    if (!ok) location.href = '/login';
  });
</script>

<nav>
  <a href="/admin">Dashboard</a> |
  <a href="/admin/ipban">IP管理</a> |
  <a href="/admin/moderation">審査キュー</a>
</nav>

<slot />
