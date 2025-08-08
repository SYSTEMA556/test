<!-- src/routes/toggle.svelte -->
<script>
  import theme from '../lib/themeStore';
</script>
<button on:click={() => theme.update(t => t === 'dark' ? 'light' : 'dark')}>
  Toggle
</button>
