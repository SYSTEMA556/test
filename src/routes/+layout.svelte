<!-- +layout.svelte -->
<script>
  import { onMount } from 'svelte';
  import { loadFont } from './lib/fontLoader';
  onMount(loadFont);
</script>
<slot/>
